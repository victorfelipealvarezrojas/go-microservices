package event

import (
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Emitter struct {
	connection *amqp.Connection
}

func (emitter *Emitter) setup() error {
	ch, err := emitter.connection.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()
	return declareExchange(ch)

}

func (emitter *Emitter) Push(event string, severity string) error {
	ch, err := emitter.connection.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()

	log.Println("pushing to channel")

	err = ch.Publish(
		"logs_topic",
		severity,
		false,
		false,
		amqp.Publishing{
			ContentType: "text/plain",
			Body:        []byte(event),
		},
	)
	if err != nil {
		return err
	}

	return nil
}

func NewEventEmiter(cnn *amqp.Connection) (Emitter, error) {
	emitter := Emitter{connection: cnn}
	if err := emitter.setup(); err != nil {
		return Emitter{}, err
	}

	return emitter, nil
}
