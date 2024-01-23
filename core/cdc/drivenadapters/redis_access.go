package drivenadapters

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/cdc/interfaces"
	"time"
)

type redisAccess struct {
	redisClient string
	redission   string
}

func NewRedisAccess(redisClient string, redission string) interfaces.RedisAccess {
	return &redisAccess{redisClient: redisClient, redission: redission}
}

func (r *redisAccess) Lock(key string, time time.Duration) (bool, error) {
	//TODO implement me
	panic("implement me")
}

func (r *redisAccess) UnLock(key string) (bool, error) {
	//TODO implement me
	panic("implement me")
}
