package interfaces

import "github.com/confluentinc/confluent-kafka-go/v2/kafka"

const (
	// poll 阻塞时间
	POLL_TIMEOUT_MS = 500
	// 允许的最大消息大小(byte)
	MAX_MESSAGE_BYTES = 20971520
	// 请求超时时间
	REQUEST_TIMEOUT_MS = 60000
	// 生产者生产消息阻塞的时间
	PRODUCE_FLUSH_TIMEOUT_MS = 100
	// 向源集群提交位移的超时时间
	COMMIT_OFFSET_TIMEOUT_MS = 30000
)

type KafkaAccess interface {
	NewKafkaConsumer(topic string, handler HandleFunc) (consumer *kafka.Consumer, err error)
	NewKafkaProducer(topic string, handler HandleFunc) (p *kafka.Producer, err error)
	DoConsume(consumer *kafka.Consumer) (m *kafka.Message, err error)
	DoCommit(consumer *kafka.Consumer) error
}

type HandleFunc func(msg []byte) error
