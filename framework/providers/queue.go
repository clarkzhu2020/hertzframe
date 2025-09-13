package providers

import (
	"hertzframe/app/jobs"
	"hertzframe/framework/queue"
)

// QueueServiceProvider is the queue service provider
type QueueServiceProvider struct{}

// NewQueueServiceProvider creates a new queue service provider
func NewQueueServiceProvider() *QueueServiceProvider {
	return &QueueServiceProvider{}
}

// Register registers the queue service provider
func (qsp *QueueServiceProvider) Register() error {
	// Initialize the queue system
	queue.Initialize()
	return nil
}

// Boot boots the queue service provider
func (qsp *QueueServiceProvider) Boot() error {
	// Register job types for deserialization
	qsp.registerJobTypes()

	// You could also start default workers here if needed
	// queue.StartWorker("default", 2)
	// queue.StartWorker("emails", 3)
	// queue.StartWorker("images", 1)
	// queue.StartWorker("reports", 1)

	return nil
}

// registerJobTypes registers all job types with the queue system
func (qsp *QueueServiceProvider) registerJobTypes() {
	// Register application job types
	queue.RegisterJob(&jobs.SendEmailJob{})
	queue.RegisterJob(&jobs.ProcessImageJob{})
	queue.RegisterJob(&jobs.GenerateReportJob{})
}
