package kafka

import (
	kafkac "github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"time"
)

const (
	firstOffset = "first"
	lastOffset  = "last"
)

type PublisherConfig struct {
	// Kafka broker
	Broker string

	// Marshaler is used to marshal messages from Watermill format into Kafka format.
	Marshaler Marshaler

	Username string
	Password string

	// OverwriteKafkaConfig holds additional sarama settings.
	OverwriteKafkaConfig *kafkac.ConfigMap

	// If true then each sent message will be wrapped with Opentelemetry tracing, provided by otelsarama.
	// OTELEnabled bool

	// Tracer is used to trace Kafka messages.
	// If nil, then no tracing will be used.
	// Tracer SaramaTracer
}

type SubscriberConfig struct {
	// Kafka broker.
	Broker string

	Username string
	Password string

	// Unmarshaler is used to unmarshal messages from Kafka format into Watermill format.
	Unmarshaler Unmarshaler

	// OverwriteSaramaConfig holds additional sarama settings.
	OverwriteKafkaConfig *kafkac.ConfigMap

	// Kafka consumer group.
	// When empty, all messages from all partitions will be returned.
	ConsumerGroup string

	// How long after Nack message should be redelivered.
	NackResendSleep time.Duration

	// How long about unsuccessful reconnecting next reconnect will occur.
	ReconnectRetrySleep time.Duration

	InitializeTopicDetails *kafkac.TopicSpecification
}
