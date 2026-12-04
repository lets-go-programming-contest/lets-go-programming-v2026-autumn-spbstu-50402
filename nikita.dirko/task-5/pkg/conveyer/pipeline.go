package conveyer

import (
	"errors"
	"sync"
)

const Undefined = "undefined"

var errChanNotFound = errors.New("chan not found")

type handlerFunc func(context.Context) error

type Pipeline struct {
	size int

	mu       sync.RWMutex
	channels map[string]chan string
	handlers []handlerFunc

	stop     chan struct{}
	stopOnce sync.Once
}

func New(size int) *Pipeline {
	return &Pipeline{
		size:     size,
		channels: make(map[string]chan string),
		stop:     make(chan struct{}),
	}
}

