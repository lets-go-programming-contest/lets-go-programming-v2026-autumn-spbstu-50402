package conveyer

import (
	"context"
	"sync"
)

type Conveyer struct {
	size       int
	channels   map[string]chan string
	handlers   []func(context.Context) error
	done       chan struct{}
	sendMu     sync.RWMutex
	registryMu sync.Mutex
	started    bool
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:       size,
		channels:   make(map[string]chan string),
		handlers:   nil,
		done:       make(chan struct{}),
		sendMu:     sync.RWMutex{},
		registryMu: sync.Mutex{},
		started:    false,
	}
}
