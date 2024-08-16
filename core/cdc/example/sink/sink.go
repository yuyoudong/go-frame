package main

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/cdc"
	log "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/logx/zapx"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/mq/kafka"
	"fmt"
)

func main() {
	c := &cdc.SinkConf{
		Broker:        "kafka-headless.resource:9097",
		KafkaUser:     "kafkaclient",
		KafkaPassword: "eisoo.com123",
		ConsumerGroup: "test-group",
	}
	topic := "af.cdc.af_configuration.object"
	sink := cdc.InitSink(c)
	sink.Register(topic, func(ctx context.Context, msg *kafka.Message) bool {
		fmt.Println(topic, string(msg.Value))
		return true
	})
	if err := sink.Start(context.Background()); err != nil {
		log.Error(err.Error())
		return
	}

	select {}
}
