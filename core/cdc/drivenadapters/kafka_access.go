package drivenadapters

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/cdc/interfaces"
	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"sync"
)

var (
	kaOnce sync.Once
	ka     interfaces.KafkaAccess
)

type kafkaAccess struct {
	appSetting string
}

func NewKafkaAccess(appSetting string) interfaces.KafkaAccess {
	kaOnce.Do(func() {
		ka = &kafkaAccess{
			appSetting: appSetting,
		}
	})

	return ka
}

func (ka *kafkaAccess) NewKafkaConsumer(topic string, handler interfaces.HandleFunc) (consumer *kafka.Consumer, err error) {
	//TODO implement me
	panic("implement me")
}

func (ka *kafkaAccess) NewKafkaProducer(topic string, handler interfaces.HandleFunc) (p *kafka.Producer, err error) {
	//TODO implement me
	panic("implement me")
}

func (ka *kafkaAccess) DoConsume(consumer *kafka.Consumer) (m *kafka.Message, err error) {
	//TODO implement me
	panic("implement me")
}

func (ka *kafkaAccess) DoCommit(consumer *kafka.Consumer) error {
	//TODO implement me
	panic("implement me")
}
