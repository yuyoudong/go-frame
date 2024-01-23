package cdc_bak

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/store/redis"
	"log"
	"testing"
)

func TestPublisher(t *testing.T) {}

func TestCron(t *testing.T) {}

func TestSubscriber(t *testing.T) {}

func TestRedsync(t *testing.T) {}

func TestDB(t *testing.T) {}

func TestInitSource(t *testing.T) {
	sourceConfig := &SourceConf{
		//DBOptions: &options.DBOptions{
		//	DBType:             "mysql",
		//	Host:               "10.4.105.62",
		//	Username:           "root",
		//	Password:           "eisoo.com123",
		//	Database:           "test",
		//	MaxIdleConnections: 20,
		//	MaxOpenConnections: 50,
		//	IsDebug:            true,
		//},
		Brokers:       []string{"10.4.105.62:31000"},
		KafkaUser:     "kafkaclient",
		KafkaPassword: "eisoo.com123",
		ClientID:      "client_1",
		RedisConfig: redis.RedisConf{
			Host: "10.4.105.62:32457",
			Pass: "eisoo.com123",
		},
		Sources: struct {
			Type     string      `json:"type"`
			Host     string      `json:"host"`
			Port     int         `json:"port"`
			Username string      `json:"username"`
			Password string      `json:"password"`
			DB       string      `json:"db"`
			Schema   string      `json:"schema"`
			Source   []*CornConf `json:"source"`
		}{
			Type:     "mysql",
			Host:     "10.4.105.62",
			Port:     31204,
			Username: "root",
			Password: "eisoo.com123",
			DB:       "test",
			Schema:   "",
			Source: []*CornConf{
				{
					Expression:          "* 0/10 * * * ?",
					Table:               "cdc_task",
					Column:              "id,name",
					IDColumnName:        "id",
					TimestampColumnName: "updated_at",
				},
			},
		},
	}
	_, err := InitSource(sourceConfig)
	if err != nil {
		log.Printf("failed to init source, err info: %v\n", err.Error())
		return
	}
}

func TestInitSink(t *testing.T) {}
