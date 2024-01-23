package kafka

import (
	"context"
	"github.com/google/uuid"
	"github.com/pkg/errors"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"sync"
	"time"
)

type Subscriber struct {
	config SubscriberConfig

	closing       chan struct{}
	subscribersWg sync.WaitGroup

	closed bool
}

// NewSubscriber creates a new Kafka Subscriber.
func NewSubscriber(config SubscriberConfig) (*Subscriber, error) {
	config.setDefaults()

	if err := config.Validate(); err != nil {
		return nil, err
	}

	//if logger == nil {
	//	logger = watermill.NewStdLogger(true, false)
	//}

	return &Subscriber{
		config: config,
		// logger: logger,

		closing: make(chan struct{}),
	}, nil
}

// NoSleep can be set to SubscriberConfig.NackResendSleep and SubscriberConfig.ReconnectRetrySleep.
const NoSleep time.Duration = -1

func (c *SubscriberConfig) setDefaults() {
	if c.OverwriteKafkaConfig == nil {
		c.OverwriteKafkaConfig = DefaultConfluentSubscriberConfig()
	}
	if c.NackResendSleep == 0 {
		c.NackResendSleep = time.Millisecond * 100
	}
	if c.ReconnectRetrySleep == 0 {
		c.ReconnectRetrySleep = time.Second
	}
}

func (c SubscriberConfig) Validate() error {
	if len(c.Brokers) == 0 {
		return errors.New("missing brokers")
	}
	if c.Unmarshaler == nil {
		return errors.New("missing unmarshaler")
	}

	return nil
}

func DefaultConfluentSubscriberConfig() *kafka.ConfigMap {
	config := &kafka.ConfigMap{
		"bootstrap.servers":         "localhost:9092",
		"client.id":                 "go.frame.publisher",
		"metadata.retry.backoff.ms": 2000,
		"api.version.request":       true,
		"retries":                   10,
		"acks":                      "all",
	}

	return config
}

// Subscribe subscribers for messages in Kafka.
//
// There are multiple subscribers spawned
func (s *Subscriber) Subscribe(ctx context.Context, topic string) (<-chan *Message, error) {
	if s.closed {
		return nil, errors.New("subscriber closed")
	}

	s.subscribersWg.Add(1)

	logFields := map[string]interface{}{
		"provider":            "kafka",
		"topic":               topic,
		"consumer_group":      s.config.ConsumerGroup,
		"kafka_consumer_uuid": uuid.NewString(),
	}
	//s.logger.Info("Subscribing to Kafka topic", logFields)

	// we don't want to have buffered channel to not consume message from Kafka when consumer is not consuming
	output := make(chan *Message)

	consumeClosed, err := s.consumeMessages(ctx, topic, output, logFields)
	if err != nil {
		s.subscribersWg.Done()
		return nil, err
	}

	go func() {
		// blocking, until s.closing is closed
		s.handleReconnects(ctx, topic, output, consumeClosed, logFields)
		close(output)
		s.subscribersWg.Done()
	}()

	return output, nil
}

func (s *Subscriber) handleReconnects(ctx context.Context, topic string, output chan *Message, consumeClosed chan struct{}, logFields map[string]interface{}) {
	for {
		// nil channel will cause deadlock
		if consumeClosed != nil {
			<-consumeClosed
			//s.logger.Info("consumeMessages stopped", logFields)
		} else {
			//s.logger.Info("empty consumeClosed", logFields)

		}

		select {
		// it's important to don't exit before consumeClosed,
		// to not trigger s.subscribersWg.Done() before consumer is closed
		case <-s.closing:
			//s.logger.Info("Closing subscriber, no reconnect needed", logFields)
			return
		case <-ctx.Done():
			//s.logger.Info("Ctx cancelled, no reconnect needed", logFields)
			return
		default:
			//s.logger.Info("Not closing, reconnecting", logFields)
		}
		//s.logger.Info("Reconnecting consumer", logFields)

		var err error
		consumeClosed, err = s.consumeMessages(ctx, topic, output, logFields)
		if err != nil {
			//s.logger.Info("Cannot reconnect messages consumer", logFields)

			if s.config.ReconnectRetrySleep != NoSleep {
				time.Sleep(s.config.ReconnectRetrySleep)
			}
			continue
		}
	}
}

func (s *Subscriber) consumeMessages(ctx context.Context, topic string, output chan *Message, logFields map[string]interface{}) (consumeMessagesClosed chan struct{}, err error) {
	//s.logger.Info("Starting consuming", logFields)

	// Start with a consumer
	c, err := kafka.NewConsumer(&kafka.ConfigMap{
		"bootstrap.servers": s.config.Brokers,
		"group.id":          s.config.ConsumerGroup,
		"auto.offset.reset": "earliest",
	})
	if err != nil {
		return nil, errors.Wrap(err, "cannot create new Kafka consumer")
	}

	consumeMessagesClosed = make(chan struct{})

	go func() {
		defer func() {
			if err := c.Close(); err != nil {
				//s.logger.Info("Cannot close consumer", logFields)
			} else {
				//s.logger.Info("Consumer closed", logFields)
			}
			close(consumeMessagesClosed)
		}()

		for {
			select {
			case <-s.closing:
				//s.logger.Info("Closing subscriber, cancelling consumeMessages", logFields)
				return
			case <-ctx.Done():
				// avoid goroutine leak
				return
			default:
				//s.logger.Info("Not closing, consuming messages", logFields)
			}

			err := c.SubscribeTopics([]string{topic}, nil)
			if err != nil {
				//s.logger.Info("Failed to subscribe to topic", logFields)
				return
			}

			for {
				msg, err := c.ReadMessage(-1)
				if err != nil {
					//s.logger.Info("Error while consuming message", logFields)
					break
				}

				// Process the message
				message := &Message{
					Payload: msg.Value,
					// Add other message properties as needed
				}
				output <- message
			}

			// c.Unsubscribe()
		}
	}()

	return consumeMessagesClosed, nil
}

// Subscribe subscribers for messages in Kafka.
//
// There are multiple subscribers spawned
//func (s *Subscriber) Subscribe(ctx context.Context, topic string) (<-chan *Message, error) {
//	if s.closed {
//		return nil, errors.New("subscriber closed")
//	}
//
//	s.subscribersWg.Add(1)
//
//	logFields := watermill.LogFields{
//		"provider":            "kafka",
//		"topic":               topic,
//		"consumer_group":      s.config.ConsumerGroup,
//		"kafka_consumer_uuid": watermill.NewShortUUID(),
//	}
//	s.logger.Info("Subscribing to Kafka topic", logFields)
//
//	// we don't want to have buffered channel to not consume message from Kafka when consumer is not consuming
//	output := make(chan *Message)
//
//	consumeClosed, err := s.consumeMessages(ctx, topic, output, logFields)
//	if err != nil {
//		s.subscribersWg.Done()
//		return nil, err
//	}
//
//	go func() {
//		// blocking, until s.closing is closed
//		s.handleReconnects(ctx, topic, output, consumeClosed, logFields)
//		close(output)
//		s.subscribersWg.Done()
//	}()
//
//	return output, nil
//}
//
//func (s *Subscriber) handleReconnects(
//	ctx context.Context,
//	topic string,
//	output chan *Message,
//	consumeClosed chan struct{},
//	logFields watermill.LogFields,
//) {
//	for {
//		// nil channel will cause deadlock
//		if consumeClosed != nil {
//			<-consumeClosed
//			s.logger.Debug("consumeMessages stopped", logFields)
//		} else {
//			s.logger.Debug("empty consumeClosed", logFields)
//		}
//
//		select {
//		// it's important to don't exit before consumeClosed,
//		// to not trigger s.subscribersWg.Done() before consumer is closed
//		case <-s.closing:
//			s.logger.Debug("Closing subscriber, no reconnect needed", logFields)
//			return
//		case <-ctx.Done():
//			s.logger.Debug("Ctx cancelled, no reconnect needed", logFields)
//			return
//		default:
//			s.logger.Debug("Not closing, reconnecting", logFields)
//		}
//
//		s.logger.Info("Reconnecting consumer", logFields)
//
//		var err error
//		consumeClosed, err = s.consumeMessages(ctx, topic, output, logFields)
//		if err != nil {
//			s.logger.Error("Cannot reconnect messages consumer", err, logFields)
//
//			if s.config.ReconnectRetrySleep != NoSleep {
//				time.Sleep(s.config.ReconnectRetrySleep)
//			}
//			continue
//		}
//	}
//}
//
//func (s *Subscriber) consumeMessages(ctx context.Context, topic string, output chan *Message, logFields watermill.LogFields) (consumeMessagesClosed chan struct{}, err error) {
//	s.logger.Info("Starting consuming", logFields)
//
//	// Start with a client
//	//client, err := sarama.NewClient(s.config.Brokers, s.config.OverwriteSaramaConfig)
//	//if err != nil {
//	//	return nil, errors.Wrap(err, "cannot create new Sarama client")
//	//}
//
//	ctx, cancel := context.WithCancel(ctx)
//	go func() {
//		select {
//		case <-s.closing:
//			s.logger.Debug("Closing subscriber, cancelling consumeMessages", logFields)
//			cancel()
//		case <-ctx.Done():
//			// avoid goroutine leak
//		}
//	}()
//
//	//consumeMessagesClosed, err = s.consumeGroupMessages(ctx, client, topic, output, logFields)
//	kafka.NewC
//
//
//	if err != nil {
//		s.logger.Debug(
//			"Starting consume failed, cancelling context",
//			logFields.Add(watermill.LogFields{"err": err}),
//		)
//		cancel()
//		return nil, err
//	}
//
//	go func() {
//		<-consumeMessagesClosed
//		s.logger.Debug("Client closed", logFields)
//	}()
//
//	return consumeMessagesClosed, nil
//}
