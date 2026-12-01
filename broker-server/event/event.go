package event

import (
	amqp "github.com/rabbitmq/amqp091-go"
)

// Exchange:Componente que recibe los mensajes de los producers y los enruta a las colas según tipo y bindings asociados.
func declareExchange(channel *amqp.Channel) error {
	return channel.ExchangeDeclare(
		"logs_topic",
		"topic",
		true,
		false,
		false,
		false,
		nil,
	)
}
