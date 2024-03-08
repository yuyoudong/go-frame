package kafka

import (
	"context"
	kafkac "github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/pkg/errors"
	"log"
)

type Publisher struct {
	config   PublisherConfig
	producer *kafkac.Producer
	admin    *kafkac.AdminClient
	closed   bool
}

// NewPublisher creates a new Kafka Publisher.
func NewPublisher(config PublisherConfig) (*Publisher, error) {
	config.setDefaults()

	if err := config.Validate(); err != nil {
		return nil, err
	}

	producer, err := kafkac.NewProducer(config.OverwriteKafkaConfig)
	if err != nil {
		return nil, errors.Wrap(err, "cannot create Kafka producer")
	}

	admin, err := kafkac.NewAdminClientFromProducer(producer)
	if err != nil {
		return nil, errors.Wrap(err, "cannot create Kafka admin")
	}

	return &Publisher{
		config:   config,
		producer: producer,
		admin:    admin,
	}, nil
}

func (c *PublisherConfig) setDefaults() {
	if c.OverwriteKafkaConfig == nil {
		c.OverwriteKafkaConfig = DefaultConfluentPublisherConfig(c.Broker, c.Username, c.Password)
	}
}

func (c PublisherConfig) Validate() error {
	if len(c.Broker) == 0 {
		return errors.New("missing brokers")
	}
	if c.Marshaler == nil {
		return errors.New("missing marshaler")
	}

	return nil
}

func DefaultConfluentPublisherConfig(broker string, username, password string) *kafkac.ConfigMap {
	config := kafkac.ConfigMap{
		"bootstrap.servers":       broker,
		"client.id":               "go.frame.publisher",
		"api.version.request":     true,
		"enable.idempotence":      true,
		"retries":                 10,
		"socket.keepalive.enable": true,
		"acks":                    "all",
		"security.protocol":       "sasl_plaintext",
	}

	// SASL
	config["sasl.mechanism"] = "PLAIN"
	config["sasl.username"] = username
	config["sasl.password"] = password

	return &config
}

// Publish publishes message to Kafka.
//
// Publish is blocking and wait for ack from Kafka.
// When one of messages delivery fails - function is interrupted.
func (p *Publisher) Publish(topic string, msgs ...*Message) error {
	if p.closed {
		return errors.New("publisher closed")
	}

	//logFields := make(watermill.LogFields, 4)
	//logFields["topic"] = topic

	for _, msg := range msgs {
		//logFields["message_uuid"] = msg.UUID
		//p.logger.Trace("Sending message to Kafka", logFields)

		kafkaMsg, err := p.config.Marshaler.Marshal(topic, msg)
		if err != nil {
			return errors.Wrapf(err, "cannot marshal message %s", msg.UUID)
		}

		deliveryChan := make(chan kafkac.Event)
		err = p.producer.Produce(&kafkac.Message{
			TopicPartition: kafkac.TopicPartition{Topic: &topic, Partition: kafkac.PartitionAny},
			Value:          kafkaMsg.Value,
		}, deliveryChan)

		if err != nil {
			return errors.Wrapf(err, "cannot produce message %s", msg.UUID)
		}

		e := <-deliveryChan
		m := e.(*kafkac.Message)
		if m.TopicPartition.Error != nil {
			return errors.Wrapf(m.TopicPartition.Error, "cannot produce message %s", msg.UUID)
		}

		//log.Printf("kafka_partition: %d, kafka_partition_offset: %d", m.TopicPartition.Partition, m.TopicPartition.Offset)
		//logFields["kafka_partition"] = m.TopicPartition.Partition
		//logFields["kafka_partition_offset"] = m.TopicPartition.Offset
		//
		//p.logger.Trace("Message sent to Kafka", logFields)
	}

	return nil
}

// ListTopicGroupIds 列出指定topic下所有的group id
func (p *Publisher) ListTopicGroupIds(topic string) ([]string, error) {
	// topic := "af.interface-svc.es-index"
	groupIds := make([]string, 0)
	consumerGroups, err := p.admin.ListConsumerGroups(context.Background())
	if err != nil {
		log.Printf("failed to list consumer groups, err info: %v", err.Error())
		return nil, err
	}

	for _, listing := range consumerGroups.Valid {
		partitionParam := []kafkac.TopicPartition{{Topic: &topic}}
		groupsPartitions := make([]kafkac.ConsumerGroupTopicPartitions, 0, 1)

		// groups = append(groups, listing.GroupID)
		groupsPartitions = append(groupsPartitions, kafkac.ConsumerGroupTopicPartitions{
			Group:      listing.GroupID,
			Partitions: partitionParam,
		})

		result, err := p.admin.ListConsumerGroupOffsets(context.Background(), groupsPartitions)
		if err != nil {
			log.Printf("failed to list consumer group offsets, err info: %v", err.Error())
			return nil, err
		}
		//log.Printf("result.ConsumerGroupsTopicPartitions: %v\n", result.ConsumerGroupsTopicPartitions)

		for _, v := range result.ConsumerGroupsTopicPartitions {
			for _, par := range v.Partitions {
				if par.Offset != kafkac.OffsetInvalid && *par.Topic == topic {
					groupIds = append(groupIds, v.Group)
				}
			}
		}
	}
	log.Printf("groupIds: %v\n", groupIds)

	return groupIds, nil
}

func (p *Publisher) Close() error {
	if p.closed {
		return nil
	}
	p.closed = true
	p.producer.Close()

	return nil
}
