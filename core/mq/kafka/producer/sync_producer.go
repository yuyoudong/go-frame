package producer

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/mq/kafka"
	"fmt"
	"github.com/IBM/sarama"
	"github.com/pkg/errors"
)

type SyncProducer struct {
	producer sarama.SyncProducer
	admin    sarama.ClusterAdmin
}

func NewSyncProducer(c *kafka.ProducerConfig) (p kafka.SyncProducer, err error) {
	var producer sarama.SyncProducer
	addr := []string{c.Addr}
	sconf := NewSaramaConfig(c)
	producer, err = sarama.NewSyncProducer(addr, sconf)
	if err != nil {
		fmt.Printf("create sync producer error %v", err.Error())
		return nil, err
	}
	admin, err := sarama.NewClusterAdmin([]string{c.Addr}, sconf)
	if err != nil {
		return nil, errors.Wrap(err, "cannot create Kafka admin")
	}
	p = &SyncProducer{producer: producer, admin: admin}
	return p, err
}

// ListTopicGroupIds 列出指定topic下所有的group id
func (p *SyncProducer) ListTopicGroupIds() ([]string, error) {
	consumerGroups, err := p.admin.ListConsumerGroups()
	if err != nil {
		return nil, err
	}
	groupIds := make([]string, 0)
	for groupId := range consumerGroups {
		groupIds = append(groupIds, groupId)
	}

	return groupIds, nil
}

func (p *SyncProducer) Produce(topic string, value []byte) error {
	msg := &sarama.ProducerMessage{
		Topic: topic,
		Key:   sarama.ByteEncoder(nil),
		Value: sarama.ByteEncoder(value),
	}
	_, _, err := p.producer.SendMessage(msg)
	return err
}

func (p *SyncProducer) ProduceWithKey(topic string, key []byte, value []byte) error {
	msg := &sarama.ProducerMessage{
		Topic: topic,
		Key:   sarama.ByteEncoder(key),
		Value: sarama.ByteEncoder(value),
	}
	_, _, err := p.producer.SendMessage(msg)
	return err
}

func (p *SyncProducer) Close() error {
	return p.producer.Close()
}
