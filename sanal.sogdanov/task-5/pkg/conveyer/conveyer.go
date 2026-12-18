package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

const Undefined = "undefined"

var (
	errAlreadyStarted  = errors.New("conveyer already started")
	errChannelNotFound = errors.New("chan not found")
	errStopped         = errors.New("conveyer stopped")
)

type Conveyer struct {
	size int

	mu       sync.RWMutex
	channels map[string]chan string
	handlers []func(context.Context) error
	started  bool

	sendMu   sync.RWMutex
	stopping chan struct{}
}

func New(size int) *Conveyer {
	if size < 0 {
		panic("channel size must be non-negative")
	}

	return &Conveyer{
		size:     size,
		mu:       sync.RWMutex{},
		channels: make(map[string]chan string),
		handlers: nil,
		started:  false,
		sendMu:   sync.RWMutex{},
		stopping: make(chan struct{}),
	}
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()
	if c.started {
		c.mu.Unlock()

		return errAlreadyStarted
	}

	c.started = true
	c.mu.Unlock()

	workerCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var workers sync.WaitGroup

	handlerErrors := make(chan error, 1)
	runHandler := func(handler func(context.Context) error) {
		defer workers.Done()

		if err := handler(workerCtx); err != nil {
			select {
			case handlerErrors <- err:
			default:
			}
		}
	}

	workers.Add(len(c.handlers))

	for _, handler := range c.handlers {
		go runHandler(handler)
	}

	var runErr error
	select {
	case <-ctx.Done():
	case runErr = <-handlerErrors:
		if contextErr := ctx.Err(); contextErr != nil && errors.Is(runErr, contextErr) {
			runErr = nil
		}
	}

	close(c.stopping)
	cancel()
	workers.Wait()

	c.sendMu.Lock()
	for _, ch := range c.channels {
		close(ch)
	}
	c.sendMu.Unlock()

	return runErr
}

func (c *Conveyer) Send(input string, data string) error {
	inputChannel, err := c.lookup(input)
	if err != nil {
		return err
	}

	c.sendMu.RLock()
	defer c.sendMu.RUnlock()

	select {
	case <-c.stopping:
		return errStopped
	default:
	}

	select {
	case <-c.stopping:
		return errStopped
	case inputChannel <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	outputChannel, err := c.lookup(output)
	if err != nil {
		return "", err
	}

	value, ok := <-outputChannel
	if !ok {
		return Undefined, nil
	}

	return value, nil
}

func (c *Conveyer) lookup(name string) (chan string, error) {
	c.mu.RLock()
	namedChannel, exists := c.channels[name]
	c.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("%w: %q", errChannelNotFound, name)
	}

	return namedChannel, nil
}
