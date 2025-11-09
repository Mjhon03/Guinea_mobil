package middleware

import (
	"strconv" // Conversión de status code a string para métricas.
	"time"    // Medición de latencias por petición.

	"github.com/gofiber/adaptor/v2"                           // Adaptador para exponer handlers net/http.
	"github.com/gofiber/fiber/v2"                             // Framework HTTP utilizado.
	"github.com/prometheus/client_golang/prometheus"          // Núcleo de métricas Prometheus.
	"github.com/prometheus/client_golang/prometheus/promauto" // Registro automático de métricas.
	"github.com/prometheus/client_golang/prometheus/promhttp" // Handler HTTP para /metrics.
	"github.com/rs/zerolog"                                   // Logger estructurado.
)

// Definimos contadores e histogramas compartidos a nivel de paquete.
var (
	httpRequestsTotal = promauto.NewCounterVec( // Contador global de peticiones procesadas.
		prometheus.CounterOpts{
			Name: "http_requests_total",                 // Nombre estándar del métrico.
			Help: "Total de peticiones HTTP procesadas", // Descripción para exposiciones.
		},
		[]string{"method", "route", "status", "tenant"}, // Etiquetas clave para segmentar.
	)
	httpRequestDuration = promauto.NewHistogramVec( // Histograma para duración de peticiones.
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",             // Nombre del histograma.
			Help:    "Distribución de la duración de peticiones", // Descripción informativa.
			Buckets: prometheus.DefBuckets,                       // Buckets por defecto.
		},
		[]string{"method", "route", "tenant"}, // Etiquetas relevantes sin status para reducir cardinalidad.
	)
)

// RequestLogger genera logs enriquecidos con request id, tenant y latencia.
func RequestLogger(log zerolog.Logger) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		start := time.Now() // Marcamos el inicio de la petición.

		err := ctx.Next() // Continuamos con la cadena de middlewares y handlers.

		duration := time.Since(start)         // Calculamos la duración total.
		status := ctx.Response().StatusCode() // Obtenemos el código de respuesta.
		method := ctx.Method()                // Método HTTP utilizado.
		route := "unmatched"                  // Ruta por defecto cuando no hay coincidencia.
		if ctx.Route() != nil {               // Validamos que exista ruta registrada.
			route = ctx.Route().Path // Recuperamos la ruta concreta.
		}
		requestID, _ := ctx.Locals(RequestIDKey).(string) // Extraemos request id del contexto.
		tenantID, _ := ctx.Locals(TenantIDKey).(string)   // Extraemos tenant id del contexto.

		event := log.Info() // Por defecto logeamos en nivel info.
		if status >= 500 {  // Para errores 5xx elevamos a error.
			event = log.Error()
		} else if status >= 400 { // Para respuestas 4xx lo marcamos como warn.
			event = log.Warn()
		}

		if err != nil { // Adjuntamos error si existe.
			event = event.Err(err)
		}

		event = event.Str("method", method). // Añadimos método HTTP.
							Str("route", route).          // Añadimos ruta asociada.
							Str("request_id", requestID). // Adjuntamos request id para trazabilidad.
							Str("tenant_id", tenantID).   // Adjuntamos tenant afectado.
							Int("status", status).        // Guardamos status final.
							Dur("duration", duration)     // Guardamos duración total.

		event.Msg("http request completed") // Generamos el log final.

		return err // Propagamos el error original (si existe).
	}
}

// RequestMetrics alimenta las métricas Prometheus con datos de la petición.
func RequestMetrics() fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		start := time.Now() // Capturamos inicio para medir latencia.

		err := ctx.Next() // Procesamos el resto de middlewares y handler.

		duration := time.Since(start) // Calculamos duración total.
		method := ctx.Method()        // Método HTTP actual.
		route := "unmatched"          // Valor por defecto si no hay ruta.
		if ctx.Route() != nil {       // Validamos existencia de la ruta.
			route = ctx.Route().Path // Obtenemos ruta registrada.
		}
		status := ctx.Response().StatusCode()           // Código de respuesta.
		tenantID, _ := ctx.Locals(TenantIDKey).(string) // Identificador del tenant.
		if tenantID == "" {                             // Normalizamos tenants vacíos.
			tenantID = "unknown"
		}

		httpRequestsTotal.WithLabelValues(method, route, strconv.Itoa(status), tenantID).Inc()   // Incrementamos contador.
		httpRequestDuration.WithLabelValues(method, route, tenantID).Observe(duration.Seconds()) // Registramos duración.

		return err // Propagamos el error recibido.
	}
}

// MetricsHandler expone las métricas en formato Prometheus.
func MetricsHandler() fiber.Handler {
	handler := promhttp.Handler()       // Handler estándar de Prometheus.
	return adaptor.HTTPHandler(handler) // Adaptamos el handler a Fiber.
}
