package queue

import (
	"encoding/json"
	"fmt"
	"reflect"
	"time"
)

// Job represents a job that can be queued for processing
type Job interface {
	Handle() error
	GetName() string
	GetQueue() string
	GetDelay() time.Duration
	GetMaxRetries() int
}

// QueuedJob represents a job in the queue with metadata
type QueuedJob struct {
	ID          string            `json:"id"`
	Queue       string            `json:"queue"`
	Name        string            `json:"name"`
	Data        string            `json:"data"` // JSON serialized job data
	Attempts    int               `json:"attempts"`
	MaxRetries  int               `json:"max_retries"`
	Delay       time.Duration     `json:"delay"`
	AvailableAt time.Time         `json:"available_at"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	FailedAt    *time.Time        `json:"failed_at,omitempty"`
	Error       string            `json:"error,omitempty"`
	Context     map[string]string `json:"context,omitempty"`
}

// Driver represents a queue driver interface
type Driver interface {
	Push(job *QueuedJob) error
	Pop(queue string) (*QueuedJob, error)
	Release(job *QueuedJob, delay time.Duration) error
	Delete(job *QueuedJob) error
	Failed(job *QueuedJob, err error) error
	Size(queue string) (int, error)
	Purge(queue string) error
}

// Queue manages job queuing and processing
type Queue struct {
	driver       Driver
	defaultQueue string
	workers      map[string]*Worker
	jobTypes     map[string]reflect.Type
}

// NewQueue creates a new queue instance
func NewQueue(driver Driver, defaultQueue string) *Queue {
	return &Queue{
		driver:       driver,
		defaultQueue: defaultQueue,
		workers:      make(map[string]*Worker),
		jobTypes:     make(map[string]reflect.Type),
	}
}

// RegisterJob registers a job type for deserialization
func (q *Queue) RegisterJob(job Job) {
	jobType := reflect.TypeOf(job)
	if jobType.Kind() == reflect.Ptr {
		jobType = jobType.Elem()
	}
	q.jobTypes[job.GetName()] = jobType
}

// Push adds a job to the queue
func (q *Queue) Push(job Job) error {
	return q.PushOn(job.GetQueue(), job)
}

// PushOn adds a job to a specific queue
func (q *Queue) PushOn(queueName string, job Job) error {
	if queueName == "" {
		queueName = q.defaultQueue
	}

	// Serialize job data
	jobData, err := json.Marshal(job)
	if err != nil {
		return fmt.Errorf("failed to serialize job: %v", err)
	}

	queuedJob := &QueuedJob{
		ID:          generateJobID(),
		Queue:       queueName,
		Name:        job.GetName(),
		Data:        string(jobData),
		Attempts:    0,
		MaxRetries:  job.GetMaxRetries(),
		Delay:       job.GetDelay(),
		AvailableAt: time.Now().Add(job.GetDelay()),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		Context:     make(map[string]string),
	}

	return q.driver.Push(queuedJob)
}

// Later pushes a job to be processed after a delay
func (q *Queue) Later(delay time.Duration, job Job) error {
	// Create a wrapper job with the specified delay
	delayedJob := &DelayedJob{
		originalJob: job,
		delay:       delay,
	}
	return q.Push(delayedJob)
}

// StartWorker starts a worker for a specific queue
func (q *Queue) StartWorker(queueName string, concurrency int) *Worker {
	if queueName == "" {
		queueName = q.defaultQueue
	}

	worker := NewWorker(q, queueName, concurrency)
	q.workers[queueName] = worker

	go worker.Start()

	return worker
}

// StopWorker stops a worker for a specific queue
func (q *Queue) StopWorker(queueName string) {
	if worker, exists := q.workers[queueName]; exists {
		worker.Stop()
		delete(q.workers, queueName)
	}
}

// StopAllWorkers stops all workers
func (q *Queue) StopAllWorkers() {
	for queueName := range q.workers {
		q.StopWorker(queueName)
	}
}

// ProcessJob processes a single job
func (q *Queue) ProcessJob(queuedJob *QueuedJob) error {
	// Find the job type
	jobType, exists := q.jobTypes[queuedJob.Name]
	if !exists {
		return fmt.Errorf("unknown job type: %s", queuedJob.Name)
	}

	// Create a new instance of the job
	jobValue := reflect.New(jobType)
	job := jobValue.Interface()

	// Deserialize job data
	if err := json.Unmarshal([]byte(queuedJob.Data), job); err != nil {
		return fmt.Errorf("failed to deserialize job: %v", err)
	}

	// Execute the job
	if jobInterface, ok := job.(Job); ok {
		return jobInterface.Handle()
	}

	return fmt.Errorf("job does not implement Job interface")
}

// Size returns the size of a queue
func (q *Queue) Size(queueName string) (int, error) {
	if queueName == "" {
		queueName = q.defaultQueue
	}
	return q.driver.Size(queueName)
}

// Purge clears all jobs from a queue
func (q *Queue) Purge(queueName string) error {
	if queueName == "" {
		queueName = q.defaultQueue
	}
	return q.driver.Purge(queueName)
}

// DelayedJob wraps a job with a delay
type DelayedJob struct {
	originalJob Job
	delay       time.Duration
}

// Handle executes the delayed job
func (dj *DelayedJob) Handle() error {
	return dj.originalJob.Handle()
}

// GetName returns the original job name
func (dj *DelayedJob) GetName() string {
	return dj.originalJob.GetName()
}

// GetQueue returns the original job queue
func (dj *DelayedJob) GetQueue() string {
	return dj.originalJob.GetQueue()
}

// GetDelay returns the delay for this job
func (dj *DelayedJob) GetDelay() time.Duration {
	return dj.delay
}

// GetMaxRetries returns the original job max retries
func (dj *DelayedJob) GetMaxRetries() int {
	return dj.originalJob.GetMaxRetries()
}

// generateJobID generates a unique job ID
func generateJobID() string {
	return fmt.Sprintf("job_%d", time.Now().UnixNano())
}
