package session

import "errors"

var (
	// ErrSessionNotFound is returned when a session is not found
	ErrSessionNotFound = errors.New("session: not found")

	// ErrSessionExpired is returned when a session has expired
	ErrSessionExpired = errors.New("session: expired")

	// ErrInvalidSessionID is returned when an invalid session ID is provided
	ErrInvalidSessionID = errors.New("session: invalid session ID")

	// ErrSessionNotStarted is returned when trying to operate on a non-started session
	ErrSessionNotStarted = errors.New("session: not started")

	// ErrDriverNotSupported is returned when an unsupported session driver is specified
	ErrDriverNotSupported = errors.New("session: driver not supported")
)
