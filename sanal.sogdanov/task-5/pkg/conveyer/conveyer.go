package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

const Undefined = "undefined"

var errStopped = errors.New("conveyer stopped")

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
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
		stopping: make(chan struct{}),
	}
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()
	if c.started {
		c.mu.Unlock()
		return errors.New("conveyer already started")
	}
	c.started = true
	c.mu.Unlock()

	workerCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var workers sync.WaitGroup
	handlerErrors := make(chan error, 1)
	for _, handler := range c.handlers {
		workers.Add(1)
		go func(run func(context.Context) error) {
			defer workers.Done()
			if err := run(workerCtx); err != nil {
				select {
				case handlerErrors <- err:
				default:
				}
			}
		}(handler)
	}

	var runErr error
	select {
	case <-ctx.Done():
		runErr = ctx.Err()
	case runErr = <-handlerErrors:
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
	ch, err := c.lookup(input)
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
	case ch <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	ch, err := c.lookup(output)
	if err != nil {
		return "", err
	}

	value, ok := <-ch
	if !ok {
		return Undefined, nil
	}
	return value, nil
}

func (c *Conveyer) lookup(name string) (chan string, error) {
	c.mu.RLock()
	ch, exists := c.channels[name]
	c.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("chan not found: %q", name)
	}
	return ch, nil
}
