package logger

import (
	"io"      // Definimos el writer dinamicamente.
	"os"      // Salida estándar tradicional.
	"strings" // Normalización de strings para nivel/formato.
	"time"    // Formato de timestamps precisos.

	"github.com/GuineaMobile/backend-init/app/shared/config" // Configuración compartida.
	"github.com/rs/zerolog"                                  // Logger estructurado.
)

// New crea un logger base con configuración común para toda la aplicación.
func New(cfg *config.Config) zerolog.Logger {
	// Nivel por defecto Info (sobrescribible desde config Logging.Level).
	level := zerolog.InfoLevel                                                   // Fallback en caso de valor vacío.
	if raw := strings.ToLower(strings.TrimSpace(cfg.Logging.Level)); raw != "" { // Normalizamos el nivel solicitado.
		if parsed, err := zerolog.ParseLevel(raw); err == nil { // Parseamos y si es válido lo usamos.
			level = parsed // Guardamos el nivel resultante.
		}
	}

	// Seleccionamos el writer según el formato deseado (json/console).
	var output io.Writer = os.Stdout                                 // Salida estándar por defecto.
	format := strings.ToLower(strings.TrimSpace(cfg.Logging.Format)) // Normalizamos el formato configurado.
	if format == "console" || format == "pretty" {                   // Soportamos alias para salida legible.
		output = zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.RFC3339Nano} // ConsoleWriter human-friendly.
	}

	// Usamos timestamps en formato ISO preciso para mantener consistencia.
	zerolog.TimeFieldFormat = time.RFC3339Nano // Formato global para marcas de tiempo.

	// Construimos un logger enriquecido con metainformación del servicio.
	return zerolog.New(output).Level(level).With(). // Instanciamos el logger y configuramos nivel/campos.
							Timestamp().                             // Adjuntamos timestamp automáticamente.
							Str("service", cfg.App.Name).            // Nombre del servicio.
							Str("version", cfg.App.Version).         // Versión del despliegue.
							Str("environment", cfg.App.Environment). // Ambiente actual.
							Logger()                                 // Finalizamos y devolvemos el logger.
}
