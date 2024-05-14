package producer

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/mq/kafka"
	"github.com/IBM/sarama"
	"time"
)

func NewSaramaConfig(c *kafka.ProducerConfig) *sarama.Config {
	conf := sarama.NewConfig()
	conf.Producer.Timeout = 100 * time.Millisecond
	if c.Mechanism != "" {
		conf.Net.SASL.Enable = true
		conf.Net.SASL.Mechanism = "PLAIN"
		conf.Net.SASL.User = c.Username
		conf.Net.SASL.Password = c.Password
		conf.Net.SASL.Handshake = true
	}
	conf.Producer.Return.Successes = true
	conf.Producer.Return.Errors = true
	return conf
}
