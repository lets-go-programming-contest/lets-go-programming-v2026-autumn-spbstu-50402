package conveyer

import (
	"context"
	"sync"
)

type workerFunc func(context.Context) error

type Conveyer struct {
	size int

	mu             sync.RWMutex
	channels       map[string]chan string
	workers        []workerFunc
	runStarted     bool
	closed         bool
	channelsClosed bool
	runCancel      context.CancelFunc
	runDone        chan struct{}

	sendMu       sync.Mutex
	senders      sync.WaitGroup
	sendsStopped bool
	sendStop     chan struct{}
}
