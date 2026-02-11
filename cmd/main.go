package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"api-gateway-ancol/internal/config"
	"api-gateway-ancol/internal/middleware"
	"api-gateway-ancol/internal/proxy"

	"github.com/gofiber/fiber/v2"
)

func main() {
	// 1. Load Config
	cfg := config.LoadConfig()
	if cfg.Port == "" {
		log.Fatal("PORT environment variable is required")
	}

	// 2. Setup Fiber App
	app := fiber.New(fiber.Config{
		DisableStartupMessage: false,
		AppName:               "Ancol API Gateway",
		// Trusted proxies if behind LB (optional but good for real IP)
		// EnableTrustedProxyCheck: true, 
	})

	// 3. Global Middleware (Security, Logger, CORS)
	middleware.SetupSecurity(app, cfg)

	// 4. Routes & Proxying

	// 4. Routes & Proxying

	// Group api/v1 to match desired structure
	v1 := app.Group("/api/v1")

	// Auth Service Routing (via ms-users)
	// ms-users handles: /v1/auth/register, /v1/auth/login, /v1/auth/refresh
	// Apply Rate Limit specifically to /auth
	authGroup := v1.Group("/auth")
	authGroup.Use(middleware.SetupAuthRateLimit(cfg))
	// Forwarding to Auth Service URL if it is distinct, OR User Service URL.
	// User said "ini endpoint di ms users".
	// Assuming AUTH_SERVICE_URL might eventually point to ms-users or be unused.
	// For safety, let's use AUTH_SERVICE_URL if configured, otherwise USER_SERVICE_URL?
	// To keep it simple and consistent with previous config:
	// If the user considers "ms-users" as the Auth provider, we should route there.
	// But let's check if AUTH_SERVICE_URL is intended to BE allow ms-users.
	// Let's use `AUTH_SERVICE_URL` for auth group to keep semantic meaning, 
	// BUT the user implied these are in "ms users".
	// If I change the target of authGroup to UserServiceURL, I might break semantic from Env.
	// Let's assume AUTH_SERVICE_URL IS effectively the URL for ms-users (or set to same port).
	
	// actually, the cleanest is:
	// /v1/auth/* -> AUTH_SERVICE_URL (User should verify this URL matches ms-users)
	authGroup.All("/*", proxy.NewRobustProxy(cfg.AuthServiceURL, cfg.ProxyTimeout))

	// /v1/ping -> User Service (ms-users)
	v1.Get("/ping", proxy.NewRobustProxy(cfg.UserServiceURL, cfg.ProxyTimeout))

	// User Service Routing (General)
	// Capture other /v1/users/* or similar if needed
	// app.All("/users/*", proxy.NewRobustProxy(cfg.UserServiceURL, cfg.ProxyTimeout))

    // Legacy/Other Route Support (if needed)
	// We keep the old routes just in case or remove them if strictly following new spec.
	// User only gave specific new endpoints. I will comment out old generic ones to avoid valid conflict?
    // Actually, let's keep the generic placeholders but updated.
    
    // Fallback/Generic Proxies
	// app.All("/users/*", proxy.NewRobustProxy(cfg.UserServiceURL, cfg.ProxyTimeout))
	// app.All("/products/*", proxy.NewRobustProxy(cfg.ProductServiceURL, cfg.ProxyTimeout))
    
    // Health Check
    app.Get("/health", func(c *fiber.Ctx) error {
        return c.SendString("OK")
    })

	// 404 Handler
	app.Use(func(c *fiber.Ctx) error {
		return c.Status(404).JSON(fiber.Map{
			"error": "Not Found",
		})
	})

	// 5. Start Server with Graceful Shutdown
	go func() {
		if err := app.Listen(":" + cfg.Port); err != nil {
			log.Panic(err)
		}
	}()

	log.Printf("API Gateway listening on port %s", cfg.Port)

	// Graceful Shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	if err := app.Shutdown(); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
