package logics

import "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/cdc/interfaces"

var (
	kafkaAccess interfaces.KafkaAccess
	redisAccess interfaces.RedisAccess
)

func SetKafkaAccess(i interfaces.KafkaAccess) {
	kafkaAccess = i
}

func SetRedisAccess(i interfaces.RedisAccess) {
	redisAccess = i
}
