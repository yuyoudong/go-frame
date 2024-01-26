package kafka

import (
	kafkac "github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/pkg/errors"
)

const UUIDHeaderKey = "_afgoframe_message_uuid"

// Marshaler marshals custom message to Kafka message.
type Marshaler interface {
	Marshal(topic string, msg *Message) (*kafkac.Message, error)
}

// Unmarshaler unmarshals Kafka's message to custom message.
type Unmarshaler interface {
	Unmarshal(*kafkac.Message) (*Message, error)
}

type MarshalerUnmarshaler interface {
	Marshaler
	Unmarshaler
}

type DefaultMarshaler struct{}

func (DefaultMarshaler) Marshal(topic string, msg *Message) (*kafkac.Message, error) {
	if value := msg.Metadata.Get(UUIDHeaderKey); value != "" {
		return nil, errors.Errorf("metadata %s is reserved by watermill for message UUID", UUIDHeaderKey)
	}

	headers := []kafkac.Header{{
		Key:   UUIDHeaderKey,
		Value: []byte(msg.UUID),
	}}
	for key, value := range msg.Metadata {
		headers = append(headers, kafkac.Header{
			Key:   key,
			Value: []byte(value),
		})
	}

	return &kafkac.Message{
		TopicPartition: kafkac.TopicPartition{Topic: &topic},
		Value:          msg.Payload,
		Headers:        headers,
	}, nil
}

func (DefaultMarshaler) Unmarshal(kafkaMsg *kafkac.Message) (*Message, error) {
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

func (j kafkaJsonWithPartitioning) Marshal(topic string, msg *Message) (*kafkac.Message, error) {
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
