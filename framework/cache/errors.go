package cache

import "errors"

var (
	// ErrCacheMiss is returned when a cache key is not found
	ErrCacheMiss = errors.New("cache: key not found")

	// ErrInvalidDriver is returned when an invalid cache driver is specified
	ErrInvalidDriver = errors.New("cache: invalid driver")

	// ErrSerializationFailed is returned when serialization fails
	ErrSerializationFailed = errors.New("cache: serialization failed")

	// ErrDeserializationFailed is returned when deserialization fails
	ErrDeserializationFailed = errors.New("cache: deserialization failed")

	// ErrConnectionFailed is returned when connection to cache backend fails
	ErrConnectionFailed = errors.New("cache: connection failed")
)
