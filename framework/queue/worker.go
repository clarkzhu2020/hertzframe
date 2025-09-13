package queue

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Worker processes jobs from a queue
type Worker struct {
	queue       *Queue
	queueName   string
	concurrency int
	ctx         context.Context
	cancel      context.CancelFunc
	wg          sync.WaitGroup
	running     bool
	mutex       sync.RWMutex
}

// NewWorker creates a new worker
func NewWorker(queue *Queue, queueName string, concurrency int) *Worker {
	ctx, cancel := context.WithCancel(context.Background())

	return &Worker{
		queue:       queue,
		queueName:   queueName,
		concurrency: concurrency,
		ctx:         ctx,
		cancel:      cancel,
		running:     false,
	}
}

// Start starts the worker
func (w *Worker) Start() {
	w.mutex.Lock()
	if w.running {
		w.mutex.Unlock()
		return
	}
	w.running = true
	w.mutex.Unlock()

	fmt.Printf("Starting worker for queue '%s' with concurrency %d\n", w.queueName, w.concurrency)

	// Start worker goroutines
	for i := 0; i < w.concurrency; i++ {
		w.wg.Add(1)
		go w.processJobs(i)
	}

	// Wait for all goroutines to finish
	w.wg.Wait()

	w.mutex.Lock()
	w.running = false
	w.mutex.Unlock()

	fmt.Printf("Worker for queue '%s' stopped\n", w.queueName)
}

// Stop stops the worker
func (w *Worker) Stop() {
	w.mutex.RLock()
	if !w.running {
		w.mutex.RUnlock()
		return
	}
	w.mutex.RUnlock()

	fmt.Printf("Stopping worker for queue '%s'\n", w.queueName)
	w.cancel()
}

// IsRunning returns whether the worker is running
func (w *Worker) IsRunning() bool {
	w.mutex.RLock()
	defer w.mutex.RUnlock()
	return w.running
}

// processJobs processes jobs in a loop
func (w *Worker) processJobs(workerID int) {
	defer w.wg.Done()

	fmt.Printf("Worker %d started for queue '%s'\n", workerID, w.queueName)

	for {
		select {
		case <-w.ctx.Done():
			fmt.Printf("Worker %d for queue '%s' received stop signal\n", workerID, w.queueName)
			return
		default:
			// Try to pop a job from the queue
			job, err := w.queue.driver.Pop(w.queueName)
			if err != nil {
				// No job available or error, wait a bit
				time.Sleep(1 * time.Second)
				continue
			}

			if job == nil {
				// No job available, wait a bit
				time.Sleep(1 * time.Second)
				continue
			}

			// Check if job is ready to be processed
			if time.Now().Before(job.AvailableAt) {
				// Job is not ready yet, release it back to the queue
				delay := job.AvailableAt.Sub(time.Now())
				if err := w.queue.driver.Release(job, delay); err != nil {
					fmt.Printf("Worker %d: Failed to release job %s: %v\n", workerID, job.ID, err)
				}
				time.Sleep(1 * time.Second)
				continue
			}

			// Process the job
			w.processJob(workerID, job)
		}
	}
}

// processJob processes a single job
func (w *Worker) processJob(workerID int, job *QueuedJob) {
	fmt.Printf("Worker %d processing job %s (%s)\n", workerID, job.ID, job.Name)

	// Increment attempts
	job.Attempts++
	job.UpdatedAt = time.Now()

	// Process the job
	err := w.queue.ProcessJob(job)

	if err != nil {
		fmt.Printf("Worker %d: Job %s failed (attempt %d/%d): %v\n",
			workerID, job.ID, job.Attempts, job.MaxRetries, err)

		// Check if we should retry
		if job.Attempts < job.MaxRetries {
			// Release job back to queue with exponential backoff delay
			delay := time.Duration(job.Attempts*job.Attempts) * time.Second
			if releaseErr := w.queue.driver.Release(job, delay); releaseErr != nil {
				fmt.Printf("Worker %d: Failed to release job %s for retry: %v\n",
					workerID, job.ID, releaseErr)
			} else {
				fmt.Printf("Worker %d: Job %s scheduled for retry in %s\n",
					workerID, job.ID, delay)
			}
		} else {
			// Max retries reached, mark as failed
			if failErr := w.queue.driver.Failed(job, err); failErr != nil {
				fmt.Printf("Worker %d: Failed to mark job %s as failed: %v\n",
					workerID, job.ID, failErr)
			} else {
				fmt.Printf("Worker %d: Job %s marked as failed after %d attempts\n",
					workerID, job.ID, job.Attempts)
			}
		}
	} else {
		// Job completed successfully
		fmt.Printf("Worker %d: Job %s completed successfully\n", workerID, job.ID)

		if delErr := w.queue.driver.Delete(job); delErr != nil {
			fmt.Printf("Worker %d: Failed to delete completed job %s: %v\n",
				workerID, job.ID, delErr)
		}
	}
}
