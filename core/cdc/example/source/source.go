package main

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/cdc"
	log "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/logx/zapx"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/store/redis"
)

func main() {
	c := &cdc.SourceConf{
		Broker:        "kafka-headless.resource:9097",
		KafkaUser:     "kafkaclient",
		KafkaPassword: "eisoo.com123",
		//ClientID:      "test-group",
		RedisConfig: redis.RedisConf{
			Host: "proton-redis-proton-redis.resource:6379",
			Type: "node",
			Pass: "eisoo.com123",
		},
		Sources: cdc.Sources{
			Type:     "mysql",
			Host:     "mariadb-mariadb-master.resource:3330",
			Username: "anyshare",
			Password: "eisoo.com123",
			DB:       "af_main",
			Schema:   "af_main",
			Source: []*cdc.CronConf{
				{
					Expression:          "0 0/1 * * * ?", // 每分钟的第0秒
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
