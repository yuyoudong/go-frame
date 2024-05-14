package consumer

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/mq/kafka"
	"log"
)

type msqHandleFuncWarp struct {
	defaultHandle kafka.MsqHandleFunc
	dispatch      map[string]kafka.MsqHandleFunc
}

func (w *msqHandleFuncWarp) Handle(ctx context.Context, msq *kafka.Message) bool {
	if len(w.dispatch) > 0 {
		if handle, ok := w.dispatch[msq.Topic]; ok {
			return handle(ctx, msq)
		}
	}

	if w.defaultHandle != nil {
		return w.defaultHandle(ctx, msq)
	}

	log.Printf("no func processed for this topic, tipic: %s", msq.Topic)
	return true
}
