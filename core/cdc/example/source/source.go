package main

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/cdc"
	log "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/logx/zapx"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/store/redis"
)

func main() {
	c := &cdc.SourceConf{
		Broker:        "10.4.71.70:9092",
		KafkaUser:     "kafkaclient",
		KafkaPassword: "eisoo.com123",
		//Mechanism:     sarama.SASLTypePlaintext,
		Mechanism: "",
		ClientID:  "data_subject",
		Version:   "2.3.1",
		RedisConfig: redis.RedisConf{
			Host: "10.4.71.70:6379",
			Type: "node",
			Pass: "eisoo.com123",
		},
		Sources: cdc.Sources{
			Type:     "mysql",
			Host:     "10.4.109.209:3330",
			Username: "anyshare",
			Password: "eisoo.com123",
			DB:       "af_main",
			Schema:   "af_main",
			Source: []*cdc.CronConf{
				{
					Expression:          "*/5 * * * * ?", // 每分钟的第0秒
					Table:               "subject_domain",
					Column:              "id,name,type,path_id,path,owners",
					IDColumnName:        "domain_id",
					TimestampColumnName: "updated_at",
				},
			},
		},
	}

	source, err := cdc.InitSource(c)
	if err != nil {
		log.Error(err.Error())
		return
	}

	source.Start()
}
