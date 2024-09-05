package main

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/cdc"
	log "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/logx/zapx"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/transport/mq/kafkax"
	"fmt"
)

func main() {
	c := &cdc.SinkConf{
		Broker:        "10.4.71.70:9092",
		KafkaUser:     "",
		KafkaPassword: "",
		Mechanism:     "",
		ConsumerGroup: "af.auth-service",
		ClientID:      "data-subject",
		Version:       "2.3.1",
	}
	topic := "af.cdc.af_main.subject_domain"
	sink := cdc.InitSink(c)
	sink.Register(topic, func(ctx context.Context, msg *kafkax.Message) bool {
		fmt.Println(topic, string(msg.Value))
		return true
	})
	if err := sink.Start(context.Background()); err != nil {
		log.Error(err.Error())
		return
	}
	select {}
}
