package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	hertzframe_redis "hertzframe/framework/redis"

	"github.com/redis/go-redis/v9"
)

// RedisDriver implements the queue Driver interface using Redis
type RedisDriver struct {
	client *hertzframe_redis.RedisClient
	prefix string
}

// NewRedisDriver creates a new Redis queue driver
func NewRedisDriver(client *hertzframe_redis.RedisClient, prefix string) *RedisDriver {
	if prefix == "" {
		prefix = "queues"
	}

	return &RedisDriver{
		client: client,
		prefix: prefix,
	}
}

// Push adds a job to the queue
func (d *RedisDriver) Push(job *QueuedJob) error {
	ctx := context.Background()

	// Serialize the job
	jobData, err := json.Marshal(job)
	if err != nil {
		return fmt.Errorf("failed to serialize job: %v", err)
	}

	// If the job should be delayed, add it to the delayed set
	if job.AvailableAt.After(time.Now()) {
		score := float64(job.AvailableAt.Unix())
		_, err = d.client.Client().ZAdd(ctx, d.delayedKey(), redis.Z{
			Score:  score,
			Member: string(jobData),
		}).Result()
		return err
	}

	// Otherwise, push to the queue list
	_, err = d.client.LPush(ctx, d.queueKey(job.Queue), string(jobData))
	return err
}

// Pop retrieves the next job from the queue
func (d *RedisDriver) Pop(queue string) (*QueuedJob, error) {
	ctx := context.Background()

	// First, move any delayed jobs that are ready
	if err := d.moveDelayedJobs(); err != nil {
		// Log error but don't fail the pop operation
	}

	// Try to pop from the queue
	result, err := d.client.BRPop(ctx, 1*time.Second, d.queueKey(queue))
	if err == hertzframe_redis.ErrKeyNotFound {
		return nil, nil // No jobs available
	}
	if err != nil {
		return nil, err
	}

	if len(result) < 2 {
		return nil, nil // No jobs available
	}

	// Deserialize the job
	var job QueuedJob
	if err := json.Unmarshal([]byte(result[1]), &job); err != nil {
		return nil, fmt.Errorf("failed to deserialize job: %v", err)
	}

	// Increment attempts
	job.Attempts++
	job.UpdatedAt = time.Now()

	return &job, nil
}

// Release puts a failed job back into the queue after a delay
func (d *RedisDriver) Release(job *QueuedJob, delay time.Duration) error {
	ctx := context.Background()

	// Update job metadata
	job.AvailableAt = time.Now().Add(delay)
	job.UpdatedAt = time.Now()

	// Serialize the job
	jobData, err := json.Marshal(job)
	if err != nil {
		return fmt.Errorf("failed to serialize job: %v", err)
	}

	// Add to delayed set
	score := float64(job.AvailableAt.Unix())
	_, err = d.client.Client().ZAdd(ctx, d.delayedKey(), redis.Z{
		Score:  score,
		Member: string(jobData),
	}).Result()

	return err
}

// Delete removes a job from the queue (marks as completed)
func (d *RedisDriver) Delete(job *QueuedJob) error {
	// For Redis, we don't need to explicitly delete successful jobs
	// as they are already removed from the queue when popped
	return nil
}

// Failed moves a job to the failed jobs set
func (d *RedisDriver) Failed(job *QueuedJob, err error) error {
	ctx := context.Background()

	// Update job metadata
	now := time.Now()
	job.FailedAt = &now
	job.Error = err.Error()
	job.UpdatedAt = now

	// Serialize the job
	jobData, err := json.Marshal(job)
	if err != nil {
		return fmt.Errorf("failed to serialize failed job: %v", err)
	}

	// Add to failed jobs set with timestamp as score
	score := float64(now.Unix())
	_, redisErr := d.client.Client().ZAdd(ctx, d.failedKey(), redis.Z{
		Score:  score,
		Member: string(jobData),
	}).Result()

	return redisErr
}

// Size returns the number of jobs in the queue
func (d *RedisDriver) Size(queue string) (int, error) {
	ctx := context.Background()

	length, err := d.client.LLen(ctx, d.queueKey(queue))
	return int(length), err
}

// Purge removes all jobs from the queue
func (d *RedisDriver) Purge(queue string) error {
	ctx := context.Background()

	_, err := d.client.Del(ctx, d.queueKey(queue))
	return err
}

// GetDelayedJobs returns jobs that are scheduled for later
func (d *RedisDriver) GetDelayedJobs() ([]*QueuedJob, error) {
	ctx := context.Background()

	results, err := d.client.Client().ZRangeWithScores(ctx, d.delayedKey(), 0, -1).Result()
	if err != nil {
		return nil, err
	}

	jobs := make([]*QueuedJob, 0, len(results))
	for _, result := range results {
		var job QueuedJob
		if err := json.Unmarshal([]byte(result.Member.(string)), &job); err != nil {
			continue // Skip invalid jobs
		}
		jobs = append(jobs, &job)
	}

	return jobs, nil
}

// GetFailedJobs returns failed jobs
func (d *RedisDriver) GetFailedJobs() ([]*QueuedJob, error) {
	ctx := context.Background()

	results, err := d.client.Client().ZRangeWithScores(ctx, d.failedKey(), 0, -1).Result()
	if err != nil {
		return nil, err
	}

	jobs := make([]*QueuedJob, 0, len(results))
	for _, result := range results {
		var job QueuedJob
		if err := json.Unmarshal([]byte(result.Member.(string)), &job); err != nil {
			continue // Skip invalid jobs
		}
		jobs = append(jobs, &job)
	}

	return jobs, nil
}

// RetryFailedJob moves a failed job back to the queue
func (d *RedisDriver) RetryFailedJob(jobID string) error {
	ctx := context.Background()

	// Find the failed job
	results, err := d.client.Client().ZRangeWithScores(ctx, d.failedKey(), 0, -1).Result()
	if err != nil {
		return err
	}

	for _, result := range results {
		var job QueuedJob
		if err := json.Unmarshal([]byte(result.Member.(string)), &job); err != nil {
			continue
		}

		if job.ID == jobID {
			// Remove from failed set
			_, err = d.client.Client().ZRem(ctx, d.failedKey(), result.Member).Result()
			if err != nil {
				return err
			}

			// Reset job state
			job.FailedAt = nil
			job.Error = ""
			job.Attempts = 0
			job.AvailableAt = time.Now()
			job.UpdatedAt = time.Now()

			// Push back to queue
			return d.Push(&job)
		}
	}

	return fmt.Errorf("failed job with ID %s not found", jobID)
}

// FlushFailedJobs removes all failed jobs
func (d *RedisDriver) FlushFailedJobs() error {
	ctx := context.Background()

	_, err := d.client.Del(ctx, d.failedKey())
	return err
}

// moveDelayedJobs moves ready delayed jobs to their respective queues
func (d *RedisDriver) moveDelayedJobs() error {
	ctx := context.Background()

	now := float64(time.Now().Unix())

	// Get jobs that are ready to be processed
	results, err := d.client.Client().ZRangeByScoreWithScores(ctx, d.delayedKey(), &redis.ZRangeBy{
		Min: "-inf",
		Max: fmt.Sprintf("%f", now),
	}).Result()

	if err != nil {
		return err
	}

	// Move each ready job to its queue
	for _, result := range results {
		var job QueuedJob
		if err := json.Unmarshal([]byte(result.Member.(string)), &job); err != nil {
			continue // Skip invalid jobs
		}

		// Remove from delayed set
		_, err = d.client.Client().ZRem(ctx, d.delayedKey(), result.Member).Result()
		if err != nil {
			continue // Skip on error
		}

		// Add to queue
		_, err = d.client.LPush(ctx, d.queueKey(job.Queue), result.Member)
		if err != nil {
			// If we can't add to queue, put back in delayed set
			d.client.Client().ZAdd(ctx, d.delayedKey(), redis.Z{
				Score:  result.Score,
				Member: result.Member,
			})
		}
	}

	return nil
}

// Helper methods for key generation
func (d *RedisDriver) queueKey(queue string) string {
	return fmt.Sprintf("%s:%s", d.prefix, queue)
}

func (d *RedisDriver) delayedKey() string {
	return fmt.Sprintf("%s:delayed", d.prefix)
}

func (d *RedisDriver) failedKey() string {
	return fmt.Sprintf("%s:failed", d.prefix)
}
