package kafkax

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/logx/zapx"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/transport"
	"github.com/Shopify/sarama"
	"go.opentelemetry.io/contrib/instrumentation/github.com/Shopify/sarama/otelsarama"
	"go.opentelemetry.io/otel"
	semconv "go.opentelemetry.io/otel/semconv/v1.17.0"
	"go.opentelemetry.io/otel/trace"
	"golang.org/x/sync/errgroup"
	"log"
	"sync"
	"time"
)

type Message struct {
	Topic     string
	Key       string
	Value     []byte
	Timestamp time.Time
}

type Config struct {
	Version  string
	Addr     string
	ClientID string
	User     string
	Password string
	GroupID  string
	Trace    trace.Tracer
}

type optionConfig struct {
	sarama.Config
	trace     trace.Tracer
	setup     func(sarama.ConsumerGroupSession) error
	cleanup   func(sarama.ConsumerGroupSession) error
	errHandle func(error)
}

func newOptionConfig(config sarama.Config) *optionConfig {
	return &optionConfig{
		Config: config,
		setup: func(session sarama.ConsumerGroupSession) error {
			return nil
		},
		cleanup: func(session sarama.ConsumerGroupSession) error {
			return nil
		},
		errHandle: func(err error) {
			log.Printf("kafka consumer err: %v", err)
		},
	}
}

type Option interface {
	apply(*optionConfig)
}

type OptionFunc func(*optionConfig)

func (f OptionFunc) apply(c *optionConfig) {
	f(c)
}

func WithSetup(f func(sarama.ConsumerGroupSession) error) Option {
	return OptionFunc(func(config *optionConfig) {
		if f != nil {
			config.setup = f
		}
	})
}

func WithCleanup(f func(sarama.ConsumerGroupSession) error) Option {
	return OptionFunc(func(config *optionConfig) {
		if f != nil {
			config.cleanup = f
		}
	})
}

func WithAutoCommit(auto bool) Option {
	return OptionFunc(func(config *optionConfig) {
		config.Consumer.Offsets.AutoCommit.Enable = auto
	})
}

func WithErrHandle(f func(error)) Option {
	return OptionFunc(func(config *optionConfig) {
		config.errHandle = f
	})
}

type MsqHandleFunc func(ctx context.Context, msg *Message) bool

type MessageHandleBaseDef struct {
	Topic  []string
	Handle MsqHandleFunc
}

type MessageHandleDef struct {
	Topic   []string
	Handle  MsqHandleFunc
	Options []Option
}

type msqHandleFuncWarp struct {
	defaultHandle MsqHandleFunc
	dispatch      map[string]MsqHandleFunc
}

func MsqHandleFuncWarp(handleDef []MessageHandleBaseDef, defaultHandle MsqHandleFunc) MsqHandleFunc {
	ret := msqHandleFuncWarp{defaultHandle: defaultHandle}

	dispatch := make(map[string]MsqHandleFunc, len(handleDef))
	for _, handle := range handleDef {
		if len(handle.Topic) < 1 || handle.Handle == nil {
			panic("incorrect definition of message handle")
		}

		for _, topic := range handle.Topic {
			if len(topic) < 1 {
				panic("incorrect definition of message handle, topic is empty")
			}

			if _, ok := dispatch[topic]; ok {
				panic("incorrect definition of message handle, multiple handles for a single topic, topic: " + topic)
			}

			dispatch[topic] = handle.Handle
		}
	}

	ret.dispatch = dispatch
	return ret.Handle
}

func (w *msqHandleFuncWarp) Handle(ctx context.Context, msq *Message) bool {
	if len(w.dispatch) > 0 {
		if handle, ok := w.dispatch[msq.Topic]; ok {
			return handle(ctx, msq)
		}
	}

	if w.defaultHandle != nil {
		return w.defaultHandle(ctx, msq)
	}

	log.Printf("no func processed for this topic, tipic: %s", msq.Topic)
	return true
}

type ConsumerService interface {
	transport.Server
	RegisterHandles([]MessageHandleDef)
}

func NewConsumerService(conf Config, handles ...MessageHandleDef) ConsumerService {
	return &consumerService{
		conf:    conf,
		handles: handles,
	}
}

type consumerService struct {
	conf    Config
	handles []MessageHandleDef

	ctx             context.Context
	mtx             sync.Mutex
	cancel          context.CancelFunc
	eg              *errgroup.Group
	consumerClients []sarama.ConsumerGroup
}

func (s *consumerService) RegisterHandles(handles []MessageHandleDef) {
	s.handles = handles
}

func (s *consumerService) init(ctx context.Context) {
	s.mtx.Lock()
	defer s.mtx.Unlock()
	ctx, s.cancel = context.WithCancel(ctx)
	s.eg, s.ctx = errgroup.WithContext(ctx)
}

func (s *consumerService) Start(ctx context.Context) error {
	s.init(ctx)

	s.checkHandles()

	if err := s.registerHandles(s.ctx); err != nil {
		return err
	}

	if err := s.eg.Wait(); err != nil {
		return err
	}

	for _, client := range s.consumerClients {
		if err := client.Close(); err != nil {
			log.Printf("failed to close consumer client, err: %v", err)
		}
	}

	return nil
}

func (s *consumerService) Stop(_ context.Context) error {
	s.mtx.Lock()
	defer s.mtx.Unlock()
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
	}

	return nil
}

func (s *consumerService) checkHandles() {
	handles := s.getHandles()
	if len(handles) < 1 {
		panic("message handle def is empty")
	}

	set := map[string]struct{}{}
	for _, handle := range handles {
		if len(handle.Topic) < 1 || handle.Handle == nil {
			panic("incorrect definition of message handle")
		}

		for _, topic := range handle.Topic {
			if len(topic) < 1 {
				panic("incorrect definition of message handle, topic is empty")
			}

			if _, ok := set[topic]; ok {
				panic("incorrect definition of message handle, multiple handles for a single topic, topic: " + topic)
			}

			set[topic] = struct{}{}
		}
	}
}

func (s *consumerService) getHandles() []MessageHandleDef {
	return s.handles
}

func (s *consumerService) registerHandles(ctx context.Context) error {
	for _, handle := range s.handles {
		if err := s.registerHandle(ctx, handle); err != nil {
			return err
		}
	}

	return nil
}

func (s *consumerService) registerHandle(ctx context.Context, handle MessageHandleDef) error {
	client, optCfg, err := s.getClient(handle.Options)
	if err != nil {
		return err
	}

	s.consumerClients = append(s.consumerClients, client)
	s.eg.Go(func() error {
		for {
			// `Consume` should be called inside an infinite loop, when a
			// server-side rebalance happens, the consumer session will need to be
			// recreated to get the new claims
			if err := client.Consume(ctx, handle.Topic, otelsarama.WrapConsumerGroupHandler(newKafkaConsumer(handle.Handle, optCfg))); err != nil {
				log.Panicf("Error from consumer: %v", err)
			}

			// check if context was cancelled, signaling that the consumer should stop
			if ctx.Err() != nil {
				return nil
			}
		}
	})

	if optCfg.errHandle != nil {
		s.eg.Go(func() error {
			for {
				select {
				case err := <-client.Errors():
					optCfg.errHandle(err)

				case <-s.ctx.Done():
					return nil
				}
			}
		})
	}

	return nil
}

func (s *consumerService) getClient(options []Option) (sarama.ConsumerGroup, *optionConfig, error) {
	kafkaVersion, err := sarama.ParseKafkaVersion(s.conf.Version)
	if err != nil {
		return nil, nil, err
	}
	config := sarama.NewConfig()
	config.Version = kafkaVersion
	config.ClientID = s.conf.ClientID
	config.Net.SASL.Enable = true
	config.Net.SASL.Mechanism = sarama.SASLTypePlaintext
	config.Net.SASL.Version = sarama.SASLHandshakeV1
	config.Net.SASL.Handshake = true
	config.Net.SASL.User = s.conf.User
	config.Net.SASL.Password = s.conf.Password
	config.Consumer.Offsets.Initial = sarama.OffsetOldest
	config.Consumer.Offsets.AutoCommit.Enable = false
	optCfg := newOptionConfig(*config)
	optCfg.trace = s.conf.Trace
	for _, option := range options {
		option.apply(optCfg)
	}

	client, err := sarama.NewConsumerGroup([]string{s.conf.Addr}, s.conf.GroupID, &optCfg.Config)
	if err != nil {
		log.Printf("failed to create kafka consumer client, err: %v", err)
		return nil, nil, err
	}

	return client, optCfg, nil
}

type kafkaConsumer struct {
	setup      func(sarama.ConsumerGroupSession) error
	cleanup    func(sarama.ConsumerGroupSession) error
	handle     func(context.Context, *sarama.ConsumerMessage) bool
	autoCommit bool
}

func newKafkaConsumer(handle MsqHandleFunc, cfg *optionConfig) sarama.ConsumerGroupHandler {
	return &kafkaConsumer{
		setup:   cfg.setup,
		cleanup: cfg.cleanup,
		handle: func(ctx context.Context, message *sarama.ConsumerMessage) bool {
			ctx = otel.GetTextMapPropagator().Extract(ctx, otelsarama.NewConsumerMessageCarrier(message))
			if cfg.trace != nil {
				ctx2, span := cfg.trace.Start(ctx, "consume message", trace.WithAttributes(
					semconv.MessagingOperationProcess,
				))
				ctx = ctx2
				defer span.End()
			}
			return handle(ctx, &Message{
				Topic:     message.Topic,
				Key:       string(message.Key),
				Value:     message.Value,
				Timestamp: message.Timestamp,
			})
		},
		autoCommit: cfg.Config.Consumer.Offsets.AutoCommit.Enable,
	}
}

// Setup is run at the beginning of a new session, before ConsumeClaim
func (c *kafkaConsumer) Setup(session sarama.ConsumerGroupSession) error {
	// Mark the consumer as ready
	zapx.Infof("start recv msg from topic: %v", session.Claims())
	return c.setup(session)
}

// Cleanup is run at the end of a session, once all ConsumeClaim goroutines have exited
func (c *kafkaConsumer) Cleanup(session sarama.ConsumerGroupSession) error {
	zapx.Infof("end recv msg from topic: %v", session.Claims())
	return c.cleanup(session)
}

// ConsumeClaim must start a consumer loop of ConsumerGroupClaim's Messages().
func (c *kafkaConsumer) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	// NOTE:
	// Do not move the code below to a goroutine.
	// The `ConsumeClaim` itself is called within a goroutine, see:
	// https://github.com/Shopify/sarama/blob/main/consumer_group.go#L27-L29
	for {
		select {
		case message := <-claim.Messages():
			if c.handle(session.Context(), message) {
				session.MarkMessage(message, "")
				if !c.autoCommit {
					session.Commit()
				}
			}

		// Should return when `session.Context()` is done.
		// If not, will raise `ErrRebalanceInProgress` or `read tcp <ip>:<port>: i/o timeout` when kafka rebalance. see:
		// https://github.com/Shopify/sarama/issues/1192
		case <-session.Context().Done():
			return nil
		}
	}
}
