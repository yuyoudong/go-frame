package interfaces

type JobService interface {
	NewJob() *Job
	RunJob(job *Job) error
}
