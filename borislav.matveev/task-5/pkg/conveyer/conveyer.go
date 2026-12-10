package conveyer

import (
	"context"
	"sync"
)

type Conveyer struct {
	size     int
	channels map[string]chan string
	handlers []func(context.Context) error
	done     chan struct{}
	sendMu   sync.RWMutex
	closed   bool
}

func New(size int) *Conveyer {
	var pipeline Conveyer

	pipeline.size = size
	pipeline.channels = make(map[string]chan string)
	pipeline.done = make(chan struct{})

	return &pipeline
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
	fn func(context.Context, chan string, chan string) error,
	input, output string,
) {
	in, out := c.channel(input), c.channel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, in, out)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	fn func(context.Context, []chan string, chan string) error,
	inputs []string, output string,
) {
	in, out := c.channelsFor(inputs), c.channel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, in, out)
	})
}

func (c *Conveyer) RegisterSeparator(
	fn func(context.Context, chan string, []chan string) error,
	input string, outputs []string,
) {
	in, out := c.channel(input), c.channelsFor(outputs)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, in, out)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	errs := make(chan error, len(c.handlers))

	var workers sync.WaitGroup

	workers.Add(len(c.handlers))

	for _, handler := range c.handlers {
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

	c.sendMu.Lock()
	defer c.sendMu.Unlock()

	c.closed = true
	for _, ch := range c.channels {
		close(ch)
	}

	return err
}
