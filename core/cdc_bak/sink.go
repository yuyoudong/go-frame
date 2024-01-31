package cdc_bak

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/transport/confluentx/kafka"
	"log"
)

type Sink struct {
	subscriber *kafka.Subscriber
}

func InitSink(config *SinkConf) (s *Sink, err error) {
	subscriber, err := kafka.NewSubscriber(kafka.SubscriberConfig{
		Broker:        config.Broker,
		Username:      config.KafkaUser,
		Password:      config.KafkaPassword,
		Unmarshaler:   kafka.DefaultMarshaler{},
		ConsumerGroup: config.ConsumerGroup,
	})
	if err != nil {
		log.Printf("failed to new subscriber, err info: %s", err.Error())
		return nil, err
	}
	sink := &Sink{subscriber: subscriber}

	return sink, nil
}

func (s *Sink) ListenAndHandle(ctx context.Context, handlerMap map[string]HandlerFunc) (err error) {
	for topic, handler := range handlerMap {
		t := topic
		h := handler
		go func() {
			messages, err := s.subscriber.Subscribe(ctx, t)
			if err != nil {
				log.Printf("failed to subscribe topic: %s, err info: %s", t, err.Error())
				return
			}
			for message := range messages {
				if err := h(t, message); err != nil {
					log.Printf("failed to consume topic: %s, err info: %s", t, err.Error())
					message.Nack()
					return
				}
				message.Ack()
			}
		}()
	}
	return nil
}
