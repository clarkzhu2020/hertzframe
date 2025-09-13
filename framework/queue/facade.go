package queue

import (
	"sync"
	"time"

	"hertzframe/framework/config"
)

var (
	// Global queue instance
	queueInstance *Queue
	// Mutex for thread safety
	queueMutex sync.RWMutex
	// Flag to check if queue is initialized
	queueInitialized bool
)

// Initialize initializes the global queue system
func Initialize() {
	queueMutex.Lock()
	defer queueMutex.Unlock()

	if !queueInitialized {
		// Initialize config if not already done
		if !config.IsSet("queue") {
			config.Initialize()
		}

		// Get queue configuration
		driver := config.GetInstance().GetString("queue.driver")
		if driver == "" {
			driver = "memory" // Default to memory driver
		}

		defaultQueue := config.GetInstance().GetString("queue.default")
		if defaultQueue == "" {
			defaultQueue = "default"
		}

		// Create driver based on configuration
		var queueDriver Driver
		switch driver {
		case "memory":
			queueDriver = NewInMemoryDriver()
		default:
			// Fallback to memory driver
			queueDriver = NewInMemoryDriver()
		}

		queueInstance = NewQueue(queueDriver, defaultQueue)
		queueInitialized = true
	}
}

// InitializeWithManager initializes the global queue system with a custom queue manager
func InitializeWithManager(queueManager *Queue) {
	queueMutex.Lock()
	defer queueMutex.Unlock()

	queueInstance = queueManager
	queueInitialized = true
}

// GetQueue returns the global queue instance
func GetQueue() *Queue {
	queueMutex.RLock()
	defer queueMutex.RUnlock()

	if !queueInitialized {
		Initialize()
	}

	return queueInstance
}

// Push adds a job to the default queue (facade)
func Push(job Job) error {
	return GetQueue().Push(job)
}

// PushOn adds a job to a specific queue (facade)
func PushOn(queueName string, job Job) error {
	return GetQueue().PushOn(queueName, job)
}

// Later pushes a job to be processed after a delay (facade)
func Later(delay time.Duration, job Job) error {
	return GetQueue().Later(delay, job)
}

// RegisterJob registers a job type for deserialization (facade)
func RegisterJob(job Job) {
	GetQueue().RegisterJob(job)
}

// StartWorker starts a worker for a specific queue (facade)
func StartWorker(queueName string, concurrency int) *Worker {
	return GetQueue().StartWorker(queueName, concurrency)
}

// StopWorker stops a worker for a specific queue (facade)
func StopWorker(queueName string) {
	GetQueue().StopWorker(queueName)
}

// StopAllWorkers stops all workers (facade)
func StopAllWorkers() {
	GetQueue().StopAllWorkers()
}

// Size returns the size of a queue (facade)
func Size(queueName string) (int, error) {
	return GetQueue().Size(queueName)
}

// Purge clears all jobs from a queue (facade)
func Purge(queueName string) error {
	return GetQueue().Purge(queueName)
}
