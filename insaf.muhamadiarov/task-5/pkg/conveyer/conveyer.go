package conveyer

import (
	"context"
	"errors"
	"sync"
)

type (
	Decorator   func(ctx context.Context, input chan string, output chan string) error
	Multiplexer func(ctx context.Context, input []chan string, output chan string) error
	Seporator   func(ctx context.Context, input chan string, outputs []chan string) error
	Handler     func(ctx context.Context) error
)

var ErrNoChannel = errors.New("chan not found")

type Conveyer struct {
	size     int
	channels map[string]chan string
	mtx      sync.RWMutex
	handlers []Handler
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
		mtx:      sync.RWMutex{},
		handlers: []Handler{},
	}
}

func (c *Conveyer) RegisterDecorator(decorator Decorator, input string, output string) {
	inputChannel := c.getOrNew(input)
	outputChannel := c.getOrNew(output)

	c.addHandler(func(ctx context.Context) error {
		return decorator(ctx, inputChannel, outputChannel)
	})
}

func (c *Conveyer) RegisterMultiplexer(multiplexer Multiplexer, inputs []string, output string) {
	inputChannels := make([]chan string, 0, len(inputs))
	outputChannel := c.getOrNew(output)

	for _, nameInput := range inputs {
		inputChannels = append(inputChannels, c.getOrNew(nameInput))
	}

	c.addHandler(func(ctx context.Context) error {
		return multiplexer(ctx, inputChannels, outputChannel)
	})
}

func (c *Conveyer) RegisterSeparator(seporator Seporator, input string, outputs []string) {
	inputChannel := c.getOrNew(input)
	outputChannels := make([]chan string, 0, len(outputs))

	for _, nameOutput := range outputs {
		outputChannels = append(outputChannels, c.getOrNew(nameOutput))
	}

	c.addHandler(func(ctx context.Context) error {
		return seporator(ctx, inputChannel, outputChannels)
	})
}

func (c *Conveyer) getOrNew(name string) chan string {
	c.mtx.Lock()
	defer c.mtx.Unlock()

	if channel, ok := c.channels[name]; ok {
		return channel
	}

	channel := make(chan string, c.size)
	c.channels[name] = channel

	return channel
}

func (c *Conveyer) addHandler(handler Handler) {
	c.mtx.Lock()
	defer c.mtx.Unlock()

	c.handlers = append(c.handlers, handler)
}

func (c *Conveyer) Channel(name string) chan string {
	c.mtx.RLock()
	defer c.mtx.RUnlock()

	return c.channels[name]
}

func (c *Conveyer) Send(input string, data string) error {
	ch := c.Channel(input)
	if ch == nil {
		return ErrNoChannel
	}

	ch <- data

	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	ch := c.Channel(output)
	if ch == nil {
		return "", ErrNoChannel
	}

	v, ok := <-ch
	if !ok {
		return "undefined", nil
	}

	return v, nil
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mtx.RLock()
	handlers := make([]Handler, len(c.handlers))
	copy(handlers, c.handlers)
	c.mtx.RUnlock()

	var (
		waitGroup sync.WaitGroup
		errMtx    sync.Mutex
		firstErr  error
	)

	for _, task := range handlers {
		waitGroup.Add(1)

		go func(handler Handler) {
			defer waitGroup.Done()

			if err := handler(ctx); err != nil {
				errMtx.Lock()
				if firstErr == nil {
					firstErr = err
				}

				errMtx.Unlock()
			}
		}(task)
	}

	waitGroup.Wait()

	return firstErr
}
