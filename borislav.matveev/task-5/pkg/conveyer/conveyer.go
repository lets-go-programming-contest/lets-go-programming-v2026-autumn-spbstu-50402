package conveyer

import (
	"context"
	"errors"
	"sync"
)

const undefined = "undefined"

var (
	errChannelNotFound = errors.New("chan not found")
	errStopped         = errors.New("conveyer stopped")
)

type Conveyer struct {
	size     int
	channels map[string]chan string
	handlers []func(context.Context) error
	done     chan struct{}
	mu       sync.Mutex
	senders  sync.WaitGroup
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
		handlers: nil,
		done:     make(chan struct{}),
		mu:       sync.Mutex{},
		senders:  sync.WaitGroup{},
	}
}

func (c *Conveyer) channel(name string) chan string {
	if c.channels[name] == nil {
		c.channels[name] = make(chan string, c.size)
	}

	return c.channels[name]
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
	close(c.done)
	workers.Wait()

	c.mu.Lock()
	defer c.mu.Unlock()

	c.senders.Wait()

	for _, ch := range c.channels {
		close(ch)
	}

	return err
}

func (c *Conveyer) beginSend(input string) (chan string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	channel := c.channels[input]
	if channel == nil {
		return nil, errChannelNotFound
	}

	select {
	case <-c.done:
		return nil, errStopped
	default:
		c.senders.Add(1)

		return channel, nil
	}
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
	channel := c.channels[output]
	c.mu.Unlock()

	if channel == nil {
		return "", errChannelNotFound
	}

	value, ok := <-channel
	if !ok {
		return undefined, nil
	}

	return value, nil
}
