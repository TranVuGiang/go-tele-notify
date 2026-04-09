package telenotify

import "errors"

var (
	ErrNilConfig   = errors.New("telenotify: config must not be nil")
	ErrNoTargets   = errors.New("telenotify: no chat targets configured")
	ErrPartialSend = errors.New("telenotify: one or more targets failed")
)
