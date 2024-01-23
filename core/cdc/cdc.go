package cdc

type KafkaClient interface {
	Subscribe(topic string, handler MessageHandler) error
	Publish(topic, msg string) error
}

type MessageHandler func(msg []byte) error
