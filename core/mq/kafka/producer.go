package kafka

type ProducerConfig struct {
	Addr      string
	Username  string
	Password  string
	Mechanism string
	RecSize   int
}

type SyncProducer interface {
	Produce(topic string, value []byte) error
	ProduceWithKey(topic string, key []byte, value []byte) error
	ListTopicGroupIds() ([]string, error)
	Close() error
}
