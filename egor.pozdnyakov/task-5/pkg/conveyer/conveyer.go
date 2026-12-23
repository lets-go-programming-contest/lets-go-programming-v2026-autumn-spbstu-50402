package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"

	"golang.org/x/sync/errgroup"
)

const undefinedData = "undefined"

var (
	ErrChanNotFound = errors.New("chan not found")
	ErrStopped      = errors.New("conveyer is stopped")
	ErrAlreadyRun   = errors.New("conveyer has already been run")
)

type (
	Decorator   func(ctx context.Context, input chan string, output chan string) error
	Multiplexer func(ctx context.Context, inputs []chan string, output chan string) error
	Separator   func(ctx context.Context, input chan string, outputs []chan string) error
)

type stage func(ctx context.Context) error

type Conveyer struct {
	size     int
	mu       sync.RWMutex
	channels map[string]chan string
	stages   []stage
	started  atomic.Bool
	stopped  chan struct{}
	senders  sync.WaitGroup
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     max(size, 0),
		mu:       sync.RWMutex{},
		channels: make(map[string]chan string),
		stages:   nil,
		started:  atomic.Bool{},
		stopped:  make(chan struct{}),
		senders:  sync.WaitGroup{},
	}
}

func (c *Conveyer) RegisterDecorator(decorator Decorator, input string, output string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inputChan := c.obtain(input)
	outputChan := c.obtain(output)

	c.stages = append(c.stages, func(ctx context.Context) error {
		return decorator(ctx, inputChan, outputChan)
	})
}

func (c *Conveyer) RegisterMultiplexer(multiplexer Multiplexer, inputs []string, output string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inputChans := c.obtainAll(inputs)
	outputChan := c.obtain(output)

	c.stages = append(c.stages, func(ctx context.Context) error {
		return multiplexer(ctx, inputChans, outputChan)
	})
}

func (c *Conveyer) RegisterSeparator(separator Separator, input string, outputs []string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inputChan := c.obtain(input)
	outputChans := c.obtainAll(outputs)

	c.stages = append(c.stages, func(ctx context.Context) error {
		return separator(ctx, inputChan, outputChans)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	if !c.started.CompareAndSwap(false, true) {
		return ErrAlreadyRun
	}

	defer c.closeChannels()

	group, groupCtx := errgroup.WithContext(ctx)

	for _, run := range c.registeredStages() {
		group.Go(func() error {
			return run(groupCtx)
		})
	}

	if err := group.Wait(); err != nil {
		return fmt.Errorf("run conveyer: %w", err)
	}

	return nil
}

func (c *Conveyer) Send(input string, data string) error {
	channel, err := c.find(input)
	if err != nil {
		return err
	}

	if err := c.beginSend(); err != nil {
		return err
	}

	defer c.senders.Done()

	select {
	case <-c.stopped:
		return ErrStopped
	case channel <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	channel, err := c.find(output)
	if err != nil {
		return "", err
	}

	data, ok := <-channel
	if !ok {
		return undefinedData, nil
	}

	return data, nil
}

func (c *Conveyer) beginSend() error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	select {
	case <-c.stopped:
		return ErrStopped
	default:
		c.senders.Add(1)

		return nil
	}
}

func (c *Conveyer) find(name string) (chan string, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	channel, ok := c.channels[name]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrChanNotFound, name)
	}

	return channel, nil
}

func (c *Conveyer) obtain(name string) chan string {
	if channel, ok := c.channels[name]; ok {
		return channel
	}

	channel := make(chan string, c.size)
	c.channels[name] = channel

	return channel
}

func (c *Conveyer) obtainAll(names []string) []chan string {
	channels := make([]chan string, 0, len(names))

	for _, name := range names {
		channels = append(channels, c.obtain(name))
	}

	return channels
}

func (c *Conveyer) registeredStages() []stage {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.stages
}

func (c *Conveyer) closeChannels() {
	c.mu.Lock()
	defer c.mu.Unlock()

	close(c.stopped)
	c.senders.Wait()

	for _, channel := range c.channels {
		close(channel)
	}
}
