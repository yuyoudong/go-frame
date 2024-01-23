package kafka

import (
	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/pkg/errors"
)

const UUIDHeaderKey = "_afgoframe_message_uuid"

// Marshaler marshals custom message to Kafka message.
type Marshaler interface {
	Marshal(topic string, msg *Message) (*kafka.Message, error)
}

// Unmarshaler unmarshals Kafka's message to custom message.
type Unmarshaler interface {
	Unmarshal(*kafka.Message) (*Message, error)
}

type MarshalerUnmarshaler interface {
	Marshaler
	Unmarshaler
}

type DefaultMarshaler struct{}

func (DefaultMarshaler) Marshal(topic string, msg *Message) (*kafka.Message, error) {
	if value := msg.Metadata.Get(UUIDHeaderKey); value != "" {
		return nil, errors.Errorf("metadata %s is reserved by watermill for message UUID", UUIDHeaderKey)
	}

	headers := []kafka.Header{{
		Key:   UUIDHeaderKey,
		Value: []byte(msg.UUID),
	}}
	for key, value := range msg.Metadata {
		headers = append(headers, kafka.Header{
			Key:   key,
			Value: []byte(value),
		})
	}

	return &kafka.Message{
		TopicPartition: kafka.TopicPartition{Topic: &topic},
		Value:          msg.Payload,
		Headers:        headers,
	}, nil
}

func (DefaultMarshaler) Unmarshal(kafkaMsg *kafka.Message) (*Message, error) {
	var messageID string
	metadata := make(Metadata, len(kafkaMsg.Headers))

	for _, header := range kafkaMsg.Headers {
		if header.Key == UUIDHeaderKey {
			messageID = string(header.Value)
		} else {
			metadata.Set(header.Key, string(header.Value))
		}
	}

	msg := NewMessage(messageID, kafkaMsg.Value)
	msg.Metadata = metadata

	return msg, nil
}

type GeneratePartitionKey func(topic string, msg *Message) (string, error)

type kafkaJsonWithPartitioning struct {
	DefaultMarshaler

	generatePartitionKey GeneratePartitionKey
}

func NewWithPartitioningMarshaler(generatePartitionKey GeneratePartitionKey) MarshalerUnmarshaler {
	return kafkaJsonWithPartitioning{generatePartitionKey: generatePartitionKey}
}

func (j kafkaJsonWithPartitioning) Marshal(topic string, msg *Message) (*kafka.Message, error) {
	kafkaMsg, err := j.DefaultMarshaler.Marshal(topic, msg)
	if err != nil {
		return nil, err
	}

	key, err := j.generatePartitionKey(topic, msg)
	if err != nil {
		return nil, errors.Wrap(err, "cannot generate partition key")
	}
	kafkaMsg.Key = []byte(key)

	return kafkaMsg, nil
}

/*
以上是使用confluent-kafka-go替换sarama的代码片段。confluent-kafka-go是一个用于与Kafka进行交互的Go语言客户端库。在这个代码片段中，我们将`sarama`替换为`confluent-kafka-go/kafka`，并相应地更改了类型和函数名称。

`Marshaler`和`Unmarshaler`接口定义了将Watermill格式的消息转换为Kafka格式的消息以及将Kafka格式的消息转换为Watermill格式的消息的方法。`DefaultMarshaler`实现了这两个接口的默认实现，它将Watermill的消息转换为Kafka的消息，并将Watermill的元数据转换为Kafka的头部。

`GeneratePartitionKey`是一个函数类型，用于生成Kafka消息的分区键。`kafkaJsonWithPartitioning`结构体实现了`MarshalerUnmarshaler`接口，并在`Marshal`方法中使用`generatePartitionKey`函数生成分区键，并将其设置为Kafka消息的键。

`NewWithPartitioningMarshaler`是一个工厂函数，用于创建带有分区键生成函数的`MarshalerUnmarshaler`实例。

`NewPublisher`和`NewSubscriber`函数是用于创建Kafka发布者和订阅者的函数。它们接受相应的配置，并返回实现了Watermill的`message.Publisher`和`message.Subscriber`接口的对象，用于与Kafka进行交互。

*/
