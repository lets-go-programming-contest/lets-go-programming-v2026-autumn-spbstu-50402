package conveyer

import (
	"context"
	"errors"
	"sync"
)

var (
	errChanNotFound    = errors.New("chan not found")
	errConveyerStopped = errors.New("conveyer stopped")
)

type Handler interface {
	Process(ctx context.Context) error
}

type Conveyer struct {
	size     int
	channels map[string]chan string
	handlers []Handler
	mutex    sync.RWMutex
	done     chan struct{}
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
		handlers: make([]Handler, 0),
		mutex:    sync.RWMutex{},
		done:     make(chan struct{}),
	}
}

func (c *Conveyer) getOrCreateChannel(name string) chan string {
	channel, ok := c.channels[name]
	if !ok {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *Conveyer) RegisterDecorator(
	handlerFunc func(context.Context, chan string, chan string) error,
	input string,
	output string,
) {
	decorator := &Decorator{
		input:  c.getOrCreateChannel(input),
		output: c.getOrCreateChannel(output),
		fn:     handlerFunc,
	}

	c.handlers = append(c.handlers, decorator)
}

func (c *Conveyer) RegisterMultiplexer(
	handlerFunc func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	inputChannels := make([]chan string, len(inputs))
	for i, name := range inputs {
		inputChannels[i] = c.getOrCreateChannel(name)
	}

	multiplexer := &Multiplexer{
		inputs: inputChannels,
		output: c.getOrCreateChannel(output),
		fn:     handlerFunc,
	}

	c.handlers = append(c.handlers, multiplexer)
}

func (c *Conveyer) RegisterSeparator(
	handlerFunc func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	outputChannels := make([]chan string, len(outputs))
	for i, name := range outputs {
		outputChannels[i] = c.getOrCreateChannel(name)
	}

	separator := &Separator{
		input:   c.getOrCreateChannel(input),
		outputs: outputChannels,
		fn:      handlerFunc,
	}

	c.handlers = append(c.handlers, separator)
}

// Run - main logic.
func (c *Conveyer) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var waitGroup sync.WaitGroup

	errChan := make(chan error, len(c.handlers))

	waitGroup.Add(len(c.handlers))

	for _, handler := range c.handlers {
		go func(h Handler) {
			defer waitGroup.Done()

			err := h.Process(ctx)
			if err != nil {
				errChan <- err
			}
		}(handler)
	}

	var result error

	select {
	case result = <-errChan:
	case <-ctx.Done():
	}

	cancel()
	close(c.done)

	waitGroup.Wait()

	c.mutex.Lock()

	for _, channel := range c.channels {
		close(channel)
	}

	c.mutex.Unlock()

	return result
}

func (c *Conveyer) Send(input string, data string) error {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	channel, ok := c.channels[input]
	if !ok {
		return errChanNotFound
	}

	select {
	case <-c.done:
		return errConveyerStopped
	default:
	}

	select {
	case channel <- data:
		return nil
	case <-c.done:
		return errConveyerStopped
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	channel, exists := c.channels[output]
	if !exists {
		return "", errChanNotFound
	}

	data, received := <-channel
	if !received {
		return "undefined", nil
	}

	return data, nil
}
