package middleware

import (
	"strings"

	"github.com/GuineaMobile/backend-init/app/shared/config"
	"github.com/gofiber/fiber/v2"
)

const tenantHeader = "X-Tenant-Id"

// TenantResolver obtiene el tenant desde el header y lo coloca en el contexto.
func TenantResolver(cfg *config.Config) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		// Leemos el tenant desde el header estandarizado.
		tenantID := strings.TrimSpace(ctx.Get(tenantHeader))
		if tenantID == "" {
			// Si no viene, caemos en el tenant por defecto configurado.
			tenantID = cfg.App.DefaultTenant
		}

		// Persistimos el tenant en el contexto para el resto de la petición.
		ctx.Locals(TenantIDKey, tenantID)
		return ctx.Next()
	}
}
