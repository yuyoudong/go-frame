package kafka

import (
	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"time"
)

const (
	firstOffset = "first"
	lastOffset  = "last"
)

type PublisherConfig struct {
	// Kafka brokers list.
	Brokers []string

	// Marshaler is used to marshal messages from Watermill format into Kafka format.
	Marshaler Marshaler

	Username string
	Password string

	// OverwriteKafkaConfig holds additional sarama settings.
	OverwriteKafkaConfig *kafka.ConfigMap

	// If true then each sent message will be wrapped with Opentelemetry tracing, provided by otelsarama.
	// OTELEnabled bool

	// Tracer is used to trace Kafka messages.
	// If nil, then no tracing will be used.
	// Tracer SaramaTracer
}

type SubscriberConfig struct {
	// Kafka brokers list.
	Brokers []string

	// Unmarshaler is used to unmarshal messages from Kafka format into Watermill format.
	Unmarshaler Unmarshaler

	// OverwriteSaramaConfig holds additional sarama settings.
	OverwriteKafkaConfig *kafka.ConfigMap

	// Kafka consumer group.
	// When empty, all messages from all partitions will be returned.
	ConsumerGroup string

	// How long after Nack message should be redelivered.
	NackResendSleep time.Duration

	// How long about unsuccessful reconnecting next reconnect will occur.
	ReconnectRetrySleep time.Duration

	InitializeTopicDetails *kafka.TopicSpecification
}

/*
以上是使用confluent-kafka-go替换sarama的代码片段。confluent-kafka-go是一个用于与Kafka进行交互的Go语言客户端库。在这个代码片段中，我们将`sarama`替换为`confluent-kafka-go/kafka`，并相应地更改了类型和函数名称。


`PublisherConfig`和`SubscriberConfig`结构体定义了Kafka发布者和订阅者的配置。`OverwriteSaramaConfig`字段被重命名为`OverwriteKafkaConfig`，并且类型由`sarama.Config`更改为`kafka.ConfigMap`。

`InitializeTopicDetails`字段在`SubscriberConfig`中被重命名为`InitializeTopicDetails`，并且类型由`sarama.TopicDetail`更改为`kafka.TopicSpecification`。

这些更改使得代码与`confluent-kafka-go`库兼容，并且可以使用该库进行Kafka的发布和订阅操作。

*/
