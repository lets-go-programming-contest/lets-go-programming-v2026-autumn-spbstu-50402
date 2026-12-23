package conveyer

import (
	"context"
	"errors"
	"sync"
)

const undefined = "undefined"

type state uint8

const (
	ready state = iota
	running
	stopped
)

var (
	errChannelNotFound = errors.New("chan not found")
	errAlreadyStarted  = errors.New("conveyer already started")
	errStopped         = errors.New("conveyer stopped")
)

type Conveyer struct {
	size     int
	channels map[string]chan string
	handlers []func(context.Context) error
	state    state
	done     chan struct{}
	mu       sync.Mutex
	senders  sync.WaitGroup
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
		handlers: nil,
		state:    ready,
		done:     make(chan struct{}),
		mu:       sync.Mutex{},
		senders:  sync.WaitGroup{},
	}
}

func (c *Conveyer) channel(name string) chan string {
	channel, ok := c.channels[name]
	if !ok {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *Conveyer) channelsFor(names []string) []chan string {
	channels := make([]chan string, len(names))
	for i, name := range names {
		channels[i] = c.channel(name)
	}

	return channels
}

func (c *Conveyer) RegisterDecorator(
	handler func(context.Context, chan string, chan string) error,
	input, output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	in, out := c.channel(input), c.channel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, in, out)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(context.Context, []chan string, chan string) error,
	inputs []string, output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	in, out := c.channelsFor(inputs), c.channel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, in, out)
	})
}

func (c *Conveyer) RegisterSeparator(
	handler func(context.Context, chan string, []chan string) error,
	input string, outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	in, out := c.channel(input), c.channelsFor(outputs)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, in, out)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()
	if c.state != ready {
		c.mu.Unlock()

		return errAlreadyStarted
	}

	c.state = running
	handlers := c.handlers
	c.mu.Unlock()

	ctx, cancel := context.WithCancel(ctx)
	errs := make(chan error, len(handlers))

	var workers sync.WaitGroup

	workers.Add(len(handlers))

	for _, handler := range handlers {
		go func() {
			defer workers.Done()

			if err := handler(ctx); err != nil {
				errs <- err
			}
		}()
	}

	var err error

	select {
	case <-ctx.Done():
	case err = <-errs:
	}

	cancel()

	c.mu.Lock()
	c.state = stopped
	close(c.done)
	c.mu.Unlock()

	workers.Wait()
	c.senders.Wait()

	c.mu.Lock()
	defer c.mu.Unlock()

	for _, ch := range c.channels {
		close(ch)
	}

	return err
}

func (c *Conveyer) beginSend(input string) (chan string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	channel, ok := c.channels[input]
	if !ok {
		return nil, errChannelNotFound
	}

	if c.state == stopped {
		return nil, errStopped
	}

	c.senders.Add(1)

	return channel, nil
}

func (c *Conveyer) Send(input, data string) error {
	channel, err := c.beginSend(input)
	if err != nil {
		return err
	}
	defer c.senders.Done()

	select {
	case channel <- data:
		return nil
	case <-c.done:
		return errStopped
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.Lock()
	channel, ok := c.channels[output]
	c.mu.Unlock()

	if !ok {
		return "", errChannelNotFound
	}

	value, open := <-channel
	if !open {
		return undefined, nil
	}

	return value, nil
}
