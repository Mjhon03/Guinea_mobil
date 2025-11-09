package middleware

import (
	"time"

	"github.com/GuineaMobile/backend-init/app/shared/config"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

// RateLimiter aplica un control básico por tenant utilizando la configuración global.
func RateLimiter(cfg *config.Config) fiber.Handler {
	return limiter.New(limiter.Config{
		// Límite global por minuto. El burst lo maneja el algoritmo sliding window.
		Max:        cfg.RateLimit.RequestsPerMinute,
		Expiration: time.Minute,
		KeyGenerator: func(ctx *fiber.Ctx) string {
			// Usamos el tenant como key principal, y caemos al IP como fallback.
			if tenantID, ok := ctx.Locals(TenantIDKey).(string); ok {
				return tenantID
			}
			return ctx.IP()
		},
		// SlidingWindow mantiene límites suaves adecuados para multi-tenant.
		LimiterMiddleware: limiter.SlidingWindow{},
	})
}
