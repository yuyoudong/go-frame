package kafka

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/transport"
	"go.opentelemetry.io/otel/trace"
	"time"
)

type ConsumerConfig struct {
	Addr      string
	Channel   string
	ClientID  string
	GroupID   string
	UserName  string
	Password  string
	Mechanism string
	Version   string
	Trace     trace.Tracer
}
type Message struct {
	Topic     string
	Key       string
	Value     []byte
	Timestamp time.Time
}

type MsqHandleFunc func(ctx context.Context, msg *Message) bool

type Consumer interface {
	transport.Server                          //跟着gin框架一起启动
	RegisterHandles(MsqHandleFunc, ...string) //注册处理方法
	Subscribe(ctx context.Context)            //开始处理消息，手动开启
}
