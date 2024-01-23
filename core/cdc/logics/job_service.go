package logics

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/cdc/interfaces"
	log "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/logx/zapx"
)

type JobService struct {
}

func (j *JobService) NewJob() *interfaces.Job {
	return &interfaces.Job{
		ID:             "",
		Status:         "",
		DataType:       "",
		IndexAlias:     "",
		ProcessedTopic: "",
		DLQTopic:       "",
	}
}

func (j *JobService) RunJob(job *interfaces.Job) error {
	// 任务故障隔离
	defer func() {
		if err := recover(); err != nil {
			log.Errorf("WriterService RunJob Panic! Panic:%+v", err)
			job.Status = interfaces.JOB_STATUS_WAITING
		}
	}()
	return nil
}
