package infrastructure

import (
	"context"
	"errors"
	"sync"

	"github.com/GuineaMobile/backend-init/app/contexts/users/domain"
	"golang.org/x/time/rate"
)

// InMemoryTenantRateLimiter implementa RateLimiterPort con un mapa en memoria.
type InMemoryTenantRateLimiter struct {
	limiterMu sync.Mutex               // Protege el mapa de accesos concurrentes.
	limiters  map[string]*rate.Limiter // Limpiador por tenant.
	rate      rate.Limit               // Límite por segundo calculado a partir de la config.
	burst     int                      // Burst máximo permitido.
}

// NewInMemoryTenantRateLimiter crea el limitador usando requests/min y burst definidos en config.
func NewInMemoryTenantRateLimiter(requestsPerMinute int, burst int) *InMemoryTenantRateLimiter {
	rateValue := rate.Limit(float64(requestsPerMinute) / 60.0) // Convertimos a peticiones por segundo.
	return &InMemoryTenantRateLimiter{                         // Retornamos la estructura inicializada.
		limiters: make(map[string]*rate.Limiter),
		rate:     rateValue,
		burst:    burst,
	}
}

// Reserve consume una unidad del rate limit para la acción indicada.
func (l *InMemoryTenantRateLimiter) Reserve(ctx context.Context, tenant domain.TenantID, action string) error {
	key := tenant.String() + ":" + action // Clave única por tenant + acción.

	l.limiterMu.Lock()             // Bloqueamos acceso al mapa.
	limiter, ok := l.limiters[key] // Buscamos un limitador existente.
	if !ok {
		limiter = rate.NewLimiter(l.rate, l.burst) // Creamos uno nuevo si no existe.
		l.limiters[key] = limiter                  // Lo guardamos en el mapa.
	}
	l.limiterMu.Unlock() // Liberamos el lock.

	if !limiter.Allow() { // Intentamos consumir un token.
		return errors.New("rate limit exceeded") // Si no hay tokens, devolvemos error genérico.
	}

	return nil // Límite respetado.
}
