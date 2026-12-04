package conveyer

import (
	"context"
	"sync"
)

type handlerFunc func(context.Context) error

type Conveyer struct {
	size     int
	mu       sync.RWMutex
	sendMu   sync.RWMutex
	channels map[string]chan string
	handlers []handlerFunc
	started  bool
	stop     chan struct{}
}

func New(size int) *Conveyer {
	if size < 0 {
		size = 0
	}

	return &Conveyer{
		size:     size,
		mu:       sync.RWMutex{},
		sendMu:   sync.RWMutex{},
		channels: make(map[string]chan string),
		handlers: make([]handlerFunc, 0),
		started:  false,
		stop:     make(chan struct{}),
	}
}

