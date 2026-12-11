//основные структуры и методы конвейера

package conveyer

import (
	"context"
	"errors"
	"sync"
)

type Handler interface {
	Process(ctx context.Context) error
}

type Conveyer struct {
	size     int
	channels map[string]chan string
	handlers []Handler

	mutex sync.RWMutex
	done  chan struct{}
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
		handlers: make([]Handler, 0),
		done:     make(chan struct{}),
	}
}

func (c *Conveyer) getOrCreateChannel(name string) chan string {
	ch, ok := c.channels[name]

	if !ok {
		ch = make(chan string, c.size)
		c.channels[name] = ch
	}

	return ch
}

// ---
func (c *Conveyer) RegisterDecorator(
	fn func(context.Context, chan string, chan string) error,
	input string,
	output string,
) {
	decorator := &Decorator{
		input:  c.getOrCreateChannel(input),
		output: c.getOrCreateChannel(output),
		fn:     fn,
	}

	c.handlers = append(c.handlers, decorator)
}

func (c *Conveyer) RegisterMultiplexer(
	fn func(context.Context, []chan string, chan string) error,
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
		fn:     fn,
	}

	c.handlers = append(c.handlers, multiplexer)
}

func (c *Conveyer) RegisterSeparator(
	fn func(context.Context, chan string, []chan string) error,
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
		fn:      fn,
	}

	c.handlers = append(c.handlers, separator)
}

// Run - main logic
func (c *Conveyer) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var wg sync.WaitGroup

	errChan := make(chan error, len(c.handlers))

	wg.Add(len(c.handlers))

	for _, handler := range c.handlers {
		go func(h Handler) {
			defer wg.Done()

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

	wg.Wait()

	c.mutex.Lock()

	for _, ch := range c.channels {
		close(ch)
	}

	c.mutex.Unlock()

	return result
}

func (c *Conveyer) Send(input string, data string) error {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	ch, ok := c.channels[input]

	if !ok {
		return errors.New("chan not found")
	}

	select {
	case <-c.done:
		return errors.New("conveyer stopped")
	default:
	}

	select {
	case ch <- data:
		return nil
	case <-c.done:
		return errors.New("conveyer stopped")
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	ch, ok := c.channels[output]

	if !ok {
		return "", errors.New("chan not found")
	}

	data, ok := <-ch

	if !ok {
		return "undefined", nil
	}

	return data, nil
}
