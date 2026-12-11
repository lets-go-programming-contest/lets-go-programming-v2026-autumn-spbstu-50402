package conveyer

import (
	"context"
	"errors"
	"sync"
)

var (
	errMissingWire     = errors.New("chan not found")
	errHalted          = errors.New("conveyer stopped")
	errAlreadyLaunched = errors.New("conveyer already launched")
)

type Factory struct {
	capacity int

	guard   sync.RWMutex
	wires   map[string]chan string
	workers []func(ctx context.Context) error

	halt      chan struct{}
	sendGuard sync.RWMutex
	launched  bool
}

func New(size int) *Factory {
	if size < 0 {
		size = 0
	}

	pipe := new(Factory)

	pipe.capacity = size
	pipe.wires = make(map[string]chan string)
	pipe.halt = make(chan struct{})

	return pipe
}
