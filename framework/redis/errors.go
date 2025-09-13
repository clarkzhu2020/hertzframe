package redis

import "errors"

// Redis-specific errors
var (
	// ErrKeyNotFound is returned when a key is not found
	ErrKeyNotFound = errors.New("redis: key not found")

	// ErrConnectionFailed is returned when connection to Redis fails
	ErrConnectionFailed = errors.New("redis: connection failed")

	// ErrInvalidConfiguration is returned when Redis configuration is invalid
	ErrInvalidConfiguration = errors.New("redis: invalid configuration")

	// ErrOperationFailed is returned when a Redis operation fails
	ErrOperationFailed = errors.New("redis: operation failed")

	// ErrLockFailed is returned when a distributed lock operation fails
	ErrLockFailed = errors.New("redis: lock failed")

	// ErrLockNotHeld is returned when trying to unlock a lock that is not held
	ErrLockNotHeld = errors.New("redis: lock not held")
)
