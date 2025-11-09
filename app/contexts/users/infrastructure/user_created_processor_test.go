package infrastructure

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/GuineaMobile/backend-init/app/contexts/users/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// TestUserCreatedEventProcessorProcess valida la actualización de la proyección y la idempotencia.
func TestUserCreatedEventProcessorProcess(t *testing.T) {
	db := setupTestDB(t)
	projection := NewUserProjectionUpdater(db)
	idempotency := NewSQLIdempotencyStore(db)
	processor := NewUserCreatedEventProcessor(projection, idempotency)

	event := domain.UserCreatedEvent{
		ID:            uuid.NewString(),
		TenantID:      "tenant-a",
		UserID:        uuid.NewString(),
		Name:          "Alice",
		Email:         "alice@example.com",
		DisplayName:   "Al",
		OccurredAt:    time.Now().UTC(),
		CorrelationID: "req-1",
	}

	payload, err := json.Marshal(event)
	require.NoError(t, err)

	require.NoError(t, processor.Process(context.Background(), payload)) // Primer procesamiento debe insertar proyección.

	var read userReadEntity
	require.NoError(t, db.First(&read, "id = ?", event.UserID).Error)
	require.Equal(t, "alice@example.com", read.Email)

	require.NoError(t, processor.Process(context.Background(), payload)) // Segundo procesamiento no debe duplicar ni fallar.

	var count int64
	require.NoError(t, db.Model(&userReadEntity{}).Where("id = ?", event.UserID).Count(&count).Error)
	require.Equal(t, int64(1), count)
}
