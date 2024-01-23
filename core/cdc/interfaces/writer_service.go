package interfaces

import "context"

type Job struct {
	ID     string
	Status string

	DataType       string
	IndexAlias     string
	ProcessedTopic string
	DLQTopic       string
}

// 每个消费协程 信息
//Status
//waiting 检测到新增topic 待创建协程
//running 正常执行中
//block 需阻塞  单个bulk请求全部错误---暂无应用
//partialFailure 单个bulk请求部分错误---暂无应用
//error 协程异常退出 待重新创建
const (
	JOB_STATUS_WAITING = "waiting"
	JOB_STATUS_RUNNING = "running"
	JOB_STATUS_ERROR   = "error"

	WATCH_JOB_TIME_MS = 3000 // 监控任务的间隔时间

	// PROCESSED_TOPIC_PREFIX = "ar.process."
	// DLQ_TOPIC_PREFIX       = "ar.error."
	// INDEX_ALIAS_PREFIX     = "ar_"

	// //正则表达式：匹配前缀ar.process.
	//TOPIC_PATTERN string = "^ar\\.process\\..*$"
)

type WriterService interface {
	StartWatchThread(ctx context.Context)
}
