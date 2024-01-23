package main

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/cdc"
	log "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/logx/zapx"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/transport/confluentx/kafka"
	"fmt"
)

func main() {
	c := &cdc.SinkConf{
		Broker:        "kafka-headless.resource:9097",
		KafkaUser:     "kafkaclient",
		KafkaPassword: "eisoo.com123",
		ConsumerGroup: "test-group",
	}
	sink, err := cdc.InitSink(c)
	if err != nil {
		return
	}

	handlerMap := map[string]cdc.HandlerFunc{
		"af.cdc.af_configuration.object": func(topic string, msg *kafka.Message) error {
			fmt.Println(topic, string(msg.Payload))
			return nil
		},
	}

	err = sink.ListenAndHandle(context.Background(), handlerMap)
	if err != nil {
		log.Error(err.Error())
		return
	}

	select {}
}
