package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"golang.org/x/sync/errgroup"
)

const undefinedData = "undefined"

var (
	ErrChanNotFound   = errors.New("chan not found")
	ErrConveyerClosed = errors.New("conveyer is closed")
)

type handlerFunc func(ctx context.Context) error

type Conveyer struct {
	mu       sync.RWMutex
	channels map[string]chan string
	handlers []handlerFunc
	chanSize int
	done     chan struct{}
}

func New(size int) *Conveyer {
	return &Conveyer{
		mu:       sync.RWMutex{},
		channels: make(map[string]chan string),
		handlers: make([]handlerFunc, 0),
		chanSize: max(size, 0),
		done:     make(chan struct{}),
	}
}

func (c *Conveyer) RegisterDecorator(
	handler func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inChan := c.getOrCreateChannel(input)
	outChan := c.getOrCreateChannel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inChan, outChan)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inChans := make([]chan string, 0, len(inputs))
	for _, name := range inputs {
		inChans = append(inChans, c.getOrCreateChannel(name))
	}

	outChan := c.getOrCreateChannel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inChans, outChan)
	})
}

func (c *Conveyer) RegisterSeparator(
	handler func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inChan := c.getOrCreateChannel(input)

	outChans := make([]chan string, 0, len(outputs))
	for _, name := range outputs {
		outChans = append(outChans, c.getOrCreateChannel(name))
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inChan, outChans)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	select {
	case <-c.done:
		return ErrConveyerClosed
	default:
	}

	defer c.closeChannels()

	c.mu.RLock()
	handlers := make([]handlerFunc, len(c.handlers))
	copy(handlers, c.handlers)
	c.mu.RUnlock()

	group, runCtx := errgroup.WithContext(ctx)

	for _, handler := range handlers {
		group.Go(func() error {
			return handler(runCtx)
		})
	}

	if err := group.Wait(); err != nil {
		return fmt.Errorf("run conveyer: %w", err)
	}

	return nil
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	channel, exists := c.channels[input]
	if !exists {
		return ErrChanNotFound
	}

	select {
	case <-c.done:
		return ErrConveyerClosed
	default:
	}

	select {
	case <-c.done:
		return ErrConveyerClosed
	case channel <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	channel, exists := c.channels[output]
	c.mu.RUnlock()

	if !exists {
		return "", ErrChanNotFound
	}

	data, ok := <-channel
	if !ok {
		return undefinedData, nil
	}

	return data, nil
}

func (c *Conveyer) getOrCreateChannel(name string) chan string {
	if channel, exists := c.channels[name]; exists {
		return channel
	}

	channel := make(chan string, c.chanSize)
	c.channels[name] = channel

	return channel
}

func (c *Conveyer) closeChannels() {
	close(c.done)

	c.mu.Lock()
	defer c.mu.Unlock()

	for _, channel := range c.channels {
		close(channel)
	}
}
