package gormx

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/log"
	"fmt"
	"gorm.io/gorm"
	"sync"
)

var (
	once sync.Once
)

func ReleaseFunc(client *gorm.DB) func() {
	return func() {
		log.Info("closing the data resources")
	}
}

func NewOnce(e Options) (client *gorm.DB, err error) {
	executed := false
	once.Do(func() {
		executed = true
		client, err = New(e)
	})
	if !executed {
		err = fmt.Errorf("db client has created")
	}
	return client, err
}
