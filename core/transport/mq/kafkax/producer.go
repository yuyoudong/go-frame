package kafkax

type ProducerConfig struct {
	Addr      string
	Username  string
	Password  string
	Mechanism string
	RecSize   int
}

type Producer interface {
	Produce(topic string, value []byte) error
	ProduceWithKey(topic string, key []byte, value []byte) error
	ListTopicGroupIds(topic string) ([]string, error)
	Close() error
}
