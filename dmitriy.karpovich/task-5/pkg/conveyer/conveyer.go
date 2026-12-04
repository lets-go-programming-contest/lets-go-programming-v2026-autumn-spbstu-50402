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
