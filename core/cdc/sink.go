package cdc

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/mq/kafka"
)

type Sink struct {
	consumer kafka.Consumer
}

func InitSink(config *SinkConf) *Sink {
	subscriber := kafka.NewConsumer(&kafka.ConsumerConfig{
		Addr:     config.Broker,
		GroupID:  config.ConsumerGroup,
		UserName: config.KafkaUser,
		Password: config.KafkaPassword,
	})
	return &Sink{consumer: subscriber}
}

func (s *Sink) Register(topic string, handler kafka.MsqHandleFunc) {
	s.consumer.RegisterHandles(handler, topic)
}

func (s *Sink) Start(ctx context.Context) error {
	return s.consumer.Start(ctx)
}
