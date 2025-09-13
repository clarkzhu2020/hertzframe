package queue

import (
	"container/list"
	"fmt"
	"sync"
	"time"
)

// InMemoryDriver implements a simple in-memory queue driver
type InMemoryDriver struct {
	queues     map[string]*list.List
	failed     map[string]*list.List
	mutex      sync.RWMutex
	failedJobs []*QueuedJob
}

// NewInMemoryDriver creates a new in-memory queue driver
func NewInMemoryDriver() *InMemoryDriver {
	return &InMemoryDriver{
		queues:     make(map[string]*list.List),
		failed:     make(map[string]*list.List),
		failedJobs: make([]*QueuedJob, 0),
	}
}

// Push adds a job to the queue
func (d *InMemoryDriver) Push(job *QueuedJob) error {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if d.queues[job.Queue] == nil {
		d.queues[job.Queue] = list.New()
	}

	d.queues[job.Queue].PushBack(job)
	return nil
}

// Pop retrieves and removes a job from the queue
func (d *InMemoryDriver) Pop(queueName string) (*QueuedJob, error) {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if d.queues[queueName] == nil || d.queues[queueName].Len() == 0 {
		return nil, nil // No jobs available
	}

	element := d.queues[queueName].Front()
	if element == nil {
		return nil, nil
	}

	job := element.Value.(*QueuedJob)
	d.queues[queueName].Remove(element)

	return job, nil
}

// Release puts a job back into the queue with a delay
func (d *InMemoryDriver) Release(job *QueuedJob, delay time.Duration) error {
	job.AvailableAt = time.Now().Add(delay)
	job.UpdatedAt = time.Now()

	return d.Push(job)
}

// Delete removes a job permanently (marks as completed)
func (d *InMemoryDriver) Delete(job *QueuedJob) error {
	// For in-memory driver, we just don't add it back to any queue
	// The job is effectively deleted when it's not in any queue
	return nil
}

// Failed marks a job as failed
func (d *InMemoryDriver) Failed(job *QueuedJob, err error) error {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	now := time.Now()
	job.FailedAt = &now
	job.Error = err.Error()
	job.UpdatedAt = now

	// Add to failed jobs list
	d.failedJobs = append(d.failedJobs, job)

	// Also add to failed queue for inspection
	failedQueueName := job.Queue + "_failed"
	if d.failed[failedQueueName] == nil {
		d.failed[failedQueueName] = list.New()
	}
	d.failed[failedQueueName].PushBack(job)

	return nil
}

// Size returns the number of jobs in a queue
func (d *InMemoryDriver) Size(queueName string) (int, error) {
	d.mutex.RLock()
	defer d.mutex.RUnlock()

	if d.queues[queueName] == nil {
		return 0, nil
	}

	return d.queues[queueName].Len(), nil
}

// Purge removes all jobs from a queue
func (d *InMemoryDriver) Purge(queueName string) error {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if d.queues[queueName] != nil {
		d.queues[queueName] = list.New()
	}

	return nil
}

// GetAllQueues returns all queue names
func (d *InMemoryDriver) GetAllQueues() []string {
	d.mutex.RLock()
	defer d.mutex.RUnlock()

	queues := make([]string, 0, len(d.queues))
	for queueName := range d.queues {
		queues = append(queues, queueName)
	}

	return queues
}

// GetFailedJobs returns all failed jobs
func (d *InMemoryDriver) GetFailedJobs() []*QueuedJob {
	d.mutex.RLock()
	defer d.mutex.RUnlock()

	// Return a copy to avoid race conditions
	result := make([]*QueuedJob, len(d.failedJobs))
	copy(result, d.failedJobs)
	return result
}

// RetryFailedJob retries a failed job
func (d *InMemoryDriver) RetryFailedJob(jobID string) error {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	// Find the failed job
	for i, job := range d.failedJobs {
		if job.ID == jobID {
			// Reset job state for retry
			job.FailedAt = nil
			job.Error = ""
			job.Attempts = 0
			job.AvailableAt = time.Now()
			job.UpdatedAt = time.Now()

			// Remove from failed jobs
			d.failedJobs = append(d.failedJobs[:i], d.failedJobs[i+1:]...)

			// Add back to the original queue
			if d.queues[job.Queue] == nil {
				d.queues[job.Queue] = list.New()
			}
			d.queues[job.Queue].PushBack(job)

			return nil
		}
	}

	return fmt.Errorf("failed job with ID %s not found", jobID)
}

// ClearFailedJobs removes all failed jobs
func (d *InMemoryDriver) ClearFailedJobs() error {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	d.failedJobs = make([]*QueuedJob, 0)
	d.failed = make(map[string]*list.List)
	return nil
}
