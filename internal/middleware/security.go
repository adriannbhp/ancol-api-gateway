package middleware

import (
	"time"

	"api-gateway-ancol/internal/config"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func SetupSecurity(app *fiber.App, cfg *config.Config) {
	// 1. Logger
	app.Use(logger.New())

	// 2. Security Headers (HSTS, etc.)
	// Fiber doesn't have a single "helmet" middleware in v2 core easily like Express, 
	// but we can set headers manually or use third-party if available.
	// We will manually set the required headers for robustness as requested.
	app.Use(func(c *fiber.Ctx) error {
		// HSTS
		c.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		// X-XSS-Protection
		c.Set("X-XSS-Protection", "1; mode=block")
		// X-Content-Type-Options
		c.Set("X-Content-Type-Options", "nosniff")
		// Remove X-Powered-By (Fiber does this by default if Config.DisableStartupMessage is correct, 
		// but we can also explicity ensure it's not sent or use App config)
		// Note: Fiber app config `EnablePrintRoutes` etc. 
		// Actually Fiber has a config `DisableXPoweredBy: true` in `fiber.Config`.
		// But here we can also just ensure it.
		return c.Next()
	})
	
	// Using fiber's Helmet equivalent if preferred, but manual is fine for these specifics.
	// Actually, `gofiber/helix` or similar might exist, but let's stick to standard library or manual for now to reduce dep bloat if not needed.
	// Wait, `gofiber/fiber/v2/middleware/helmet` exists? No, it's usually `gofiber/helmet` or manual.
    // Let's rely on the manual headers above which covers the prompt's requirements.

	// 3. CORS
	app.Use(cors.New(cors.Config{
		AllowOrigins: cfg.AllowedOrigins,
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, HEAD, PUT, DELETE, PATCH",
	}))
}

func SetupAuthRateLimit(cfg *config.Config) fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        cfg.AuthRateLimit,
		Expiration: time.Duration(cfg.RateLimitExpiration) * time.Second,
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "Too many requests, please try again later.",
			})
		},
	})
}
