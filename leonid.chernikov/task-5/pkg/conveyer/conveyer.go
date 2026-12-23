package conveyer

import (
	"context"
	"errors"
	"sync"
)

var (
	errChanNotFound           = errors.New("chan not found")
	errConveyerStopped        = errors.New("conveyer stopped")
	errConveyerAlreadyStarted = errors.New("conveyer already started")
)

const undefinedValue = "undefined"

type Handler interface {
	Process(ctx context.Context) error
}

type Conveyer struct {
	size          int
	channels      map[string]chan string
	handlers      []Handler
	mutex         sync.RWMutex
	registryMutex sync.Mutex
	done          chan struct{}
	started       bool
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:          size,
		channels:      make(map[string]chan string),
		handlers:      make([]Handler, 0),
		mutex:         sync.RWMutex{},
		registryMutex: sync.Mutex{},
		done:          make(chan struct{}),
		started:       false,
	}
}

func (c *Conveyer) getOrCreateChannel(name string) chan string {
	channel, exists := c.channels[name]
	if !exists {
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
	c.registryMutex.Lock()
	defer c.registryMutex.Unlock()

	if c.started {
		return
	}

	decorator := newDecorator(
		handlerFunc,
		c.getOrCreateChannel(input),
		c.getOrCreateChannel(output),
	)

	c.handlers = append(c.handlers, decorator)
}

func (c *Conveyer) RegisterMultiplexer(
	handlerFunc func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	c.registryMutex.Lock()
	defer c.registryMutex.Unlock()

	if c.started {
		return
	}

	inputChannels := make([]chan string, len(inputs))

	for i, name := range inputs {
		inputChannels[i] = c.getOrCreateChannel(name)
	}

	multiplexer := newMultiplexer(
		handlerFunc,
		inputChannels,
		c.getOrCreateChannel(output),
	)

	c.handlers = append(c.handlers, multiplexer)
}

func (c *Conveyer) RegisterSeparator(
	handlerFunc func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	c.registryMutex.Lock()
	defer c.registryMutex.Unlock()

	if c.started {
		return
	}

	outputChannels := make([]chan string, len(outputs))

	for i, name := range outputs {
		outputChannels[i] = c.getOrCreateChannel(name)
	}

	separator := newSeparator(
		handlerFunc,
		c.getOrCreateChannel(input),
		outputChannels,
	)

	c.handlers = append(c.handlers, separator)
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.registryMutex.Lock()

	if c.started {
		c.registryMutex.Unlock()

		return errConveyerAlreadyStarted
	}

	c.started = true
	c.registryMutex.Unlock()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var waitGroup sync.WaitGroup

	errChan := make(chan error, len(c.handlers))

	waitGroup.Add(len(c.handlers))

	for _, handler := range c.handlers {
		go func(handler Handler) {
			defer waitGroup.Done()

			err := handler.Process(ctx)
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
	c.registryMutex.Lock()
	channel, exists := c.channels[input]
	c.registryMutex.Unlock()

	if !exists {
		return errChanNotFound
	}

	c.mutex.RLock()
	defer c.mutex.RUnlock()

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
	c.registryMutex.Lock()
	channel, exists := c.channels[output]
	c.registryMutex.Unlock()

	if !exists {
		return "", errChanNotFound
	}

	data, received := <-channel
	if !received {
		return undefinedValue, nil
	}

	return data, nil
}
