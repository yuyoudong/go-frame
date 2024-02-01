package main

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/cdc_bak"
	log "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/logx/zapx"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/store/redis"
)

func main() {
	c := &cdc_bak.SourceConf{
		Broker:        "kafka-headless.resource:9097",
		KafkaUser:     "kafkaclient",
		KafkaPassword: "eisoo.com123",
		//ClientID:      "test-group",
		RedisConfig: redis.RedisConf{
			Host: "proton-redis-proton-redis.resource:6379",
			Type: "node",
			Pass: "eisoo.com123",
		},
		Sources: cdc_bak.Sources{
			Type:     "mysql",
			Host:     "mariadb-mariadb-master.resource:3330",
			Username: "anyshare",
			Password: "eisoo.com123",
			DB:       "af_configuration",
			Schema:   "af_configuration",
			Source: []*cdc_bak.CronConf{
				{
					Expression:          "0 0/1 * * * ?", // 每分钟的第0秒
					Table:               "object",
					Column:              "id,name,path_id,path,type,created_at,updated_at,deleted_at",
					IDColumnName:        "created_at",
					TimestampColumnName: "updated_at",
				},
			},
		},
	}

	source, err := cdc_bak.InitSource(c)
	if err != nil {
		log.Error(err.Error())
		return
	}

	source.Start()
}
