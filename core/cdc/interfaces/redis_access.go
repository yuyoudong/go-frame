package interfaces

import "time"

type RedisAccess interface {
	Lock(key string, time time.Duration) (bool, error)
	UnLock(key string) (bool, error)
}
