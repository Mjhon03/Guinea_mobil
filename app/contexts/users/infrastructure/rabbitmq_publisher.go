package infrastructure

import (
	"context"
	"encoding/json"

	"github.com/GuineaMobile/backend-init/app/contexts/users/application/commands"
	"github.com/GuineaMobile/backend-init/app/contexts/users/domain"
	"github.com/streadway/amqp"
)

// RabbitMQUserPublisher publica eventos de usuario en RabbitMQ.
type RabbitMQUserPublisher struct {
	conn       *amqp.Connection // Conexión al broker.
	exchange   string           // Exchange donde se emitirá el evento.
	routingKey string           // Routing key asociada al evento.
}

// NewRabbitMQUserPublisher crea el publisher recibiendo la conexión y datos del exchange.
func NewRabbitMQUserPublisher(conn *amqp.Connection, exchange string, routingKey string) *RabbitMQUserPublisher {
	return &RabbitMQUserPublisher{ // Construimos la estructura.
		conn:       conn,
		exchange:   exchange,
		routingKey: routingKey,
	}
}

// PublishUserCreated serializa el evento y lo publica en RabbitMQ.
func (p *RabbitMQUserPublisher) PublishUserCreated(ctx context.Context, event domain.UserCreatedEvent) error {
	channel, err := p.conn.Channel() // Abrimos un canal.
	if err != nil {
		return err
	}
	defer channel.Close() // Cerramos el canal al terminar.

	payload, err := json.Marshal(event) // Serializamos el evento a JSON.
	if err != nil {
		return err
	}

	message := amqp.Publishing{ // Construimos el mensaje de RabbitMQ.
		ContentType:   "application/json",
		Body:          payload,
		CorrelationId: event.CorrelationID,
	}

	select {
	case <-ctx.Done(): // Si el contexto fue cancelado, devolvemos el error correspondiente.
		return ctx.Err()
	default:
		return channel.Publish(p.exchange, p.routingKey, false, false, message) // Publicamos el mensaje.
	}
}

// Aseguramos que RabbitMQUserPublisher cumple la interfaz de aplicación.
var _ commands.UserEventPublisher = (*RabbitMQUserPublisher)(nil)
