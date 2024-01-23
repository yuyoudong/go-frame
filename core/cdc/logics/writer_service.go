package logics

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/cdc/interfaces"
	log "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/logx/zapx"
	"sync"
	"time"
)

var (
	watcherOnce sync.Once
	watcherSer  interfaces.WriterService
)

var cornjobs = []cornjob{
	{"* * * . * *", "table", "filed"},
	{"* * * . * *", "table", "filed"},
	{"* * * . * *", "table", "filed"},
	{"* * * . * *", "table", "filed"},
	{"* * * . * *", "table", "filed"},
}

type cornjob struct {
	Expression string // corn job 表达式
	Table      string // 需要同步的表名称
	Field      string // 需要同步的字段名称
}

type writerService struct {
	appSetting  string
	kafkaAccess interfaces.KafkaAccess
	redisAccess interfaces.RedisAccess
	jobService  interfaces.JobService
	jobMap      sync.Map
}

func NewWriterService(appSetting string) interfaces.WriterService {
	watcherOnce.Do(func() {
		watcherSer = &writerService{
			appSetting: appSetting,
		}
	})

	return watcherSer
}

func (w *writerService) StartWatchThread(ctx context.Context) {
	w.loadJobs()
	go w.watchAllJobs(ctx)
}

func (w *writerService) watchAllJobs(ctx context.Context) {
	for {
		w.dispatch(ctx)
		time.Sleep(200 * time.Millisecond)
	}
}

func (w *writerService) loadJobs() {
	for _, job := range cornjobs {
		w.jobMap.Store(job.Expression, job)
	}
}

func (w *writerService) dispatch(ctx context.Context) {
	// 每次调度 故障隔离
	defer func() {
		if err := recover(); err != nil {
			log.Errorf("WriterService dispatch Panic: %+v", err)
		}
	}()

	w.jobMap.Range(func(key, value any) bool {
		// t := key.(string)
		job := value.(*interfaces.Job)
		go func() {
			if err := w.jobService.RunJob(job); err != nil {
				log.Errorf("WriterService dispatch jobService RunJob [Topic:%s][IndexAlias:%s] error: %+v", job.ProcessedTopic, job.IndexAlias, err)
			}
		}()
		return true
	})
	log.Debug("WriterService dispatch is Working")
}
