package middleware

import (
	"os"
	"strings"

	"github.com/GuineaMobile/backend-init/app/shared/config"
	"github.com/gofiber/fiber/v2"
)

// FeatureFlagLoader carga banderas de acuerdo a la estrategia definida en la configuración.
// Por ahora sólo soporta obtener banderas desde variables de entorno con el prefijo FEATURE_FLAG_.
func FeatureFlagLoader(cfg *config.Config) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		flags := map[string]bool{}
		if strings.EqualFold(cfg.Feature.Source, "env") {
			// Recorremos las variables de entorno y recogemos las que inician con FEATURE_FLAG_.
			for _, e := range os.Environ() {
				if !strings.HasPrefix(e, "FEATURE_FLAG_") {
					continue
				}
				parts := strings.SplitN(e, "=", 2)
				if len(parts) != 2 {
					continue
				}
				key := strings.TrimPrefix(parts[0], "FEATURE_FLAG_")
				value := strings.EqualFold(parts[1], "true")
				// Normalizamos la clave en minúsculas para comparación sencilla.
				flags[strings.ToLower(key)] = value
			}
		}

		// Exponemos el map con banderas al resto de la cadena.
		ctx.Locals(FeatureFlagsKey, flags)
		return ctx.Next()
	}
}
