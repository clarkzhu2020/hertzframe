package queue

import "time"

// BaseJob provides default implementations for Job interface
type BaseJob struct {
	JobName    string        `json:"job_name"`
	QueueName  string        `json:"queue_name"`
	Delay      time.Duration `json:"delay"`
	MaxRetries int           `json:"max_retries"`
}

// NewBaseJob creates a new base job
func NewBaseJob(name, queue string) *BaseJob {
	return &BaseJob{
		JobName:    name,
		QueueName:  queue,
		Delay:      0,
		MaxRetries: 3,
	}
}

// GetName returns the job name
func (bj *BaseJob) GetName() string {
	return bj.JobName
}

// GetQueue returns the queue name
func (bj *BaseJob) GetQueue() string {
	if bj.QueueName == "" {
		return "default"
	}
	return bj.QueueName
}

// GetDelay returns the job delay
func (bj *BaseJob) GetDelay() time.Duration {
	return bj.Delay
}

// GetMaxRetries returns the maximum retry attempts
func (bj *BaseJob) GetMaxRetries() int {
	return bj.MaxRetries
}

// SetDelay sets the job delay
func (bj *BaseJob) SetDelay(delay time.Duration) {
	bj.Delay = delay
}

// SetMaxRetries sets the maximum retry attempts
func (bj *BaseJob) SetMaxRetries(retries int) {
	bj.MaxRetries = retries
}

// SetQueue sets the queue name
func (bj *BaseJob) SetQueue(queue string) {
	bj.QueueName = queue
}
