package conveyer

import (
	"context"
	"fmt"
	"sync"
)

type (
	decoratorFunc   func(ctx context.Context, input chan string, output chan string) error
	multiplexerFunc func(ctx context.Context, inputs []chan string, output chan string) error
	separatorFunc   func(ctx context.Context, input chan string, outputs []chan string) error
)

type decorator struct {
	handler decoratorFunc
	input   string
	output  string
}

type multiplexer struct {
	handler multiplexerFunc
	inputs  []string
	output  string
}

type separator struct {
	handler separatorFunc
	input   string
	outputs []string
}

type chanNotFoundError struct {
	id string
}

func (e *chanNotFoundError) Error() string {
	return fmt.Sprintf("conveyer: chan not found: %q", e.id)
}

type execution struct {
	cancel    context.CancelFunc
	waitGroup sync.WaitGroup
	errOnce   sync.Once
	err       error
}

func (e *execution) start(handler func() error) {
	e.waitGroup.Add(1)

	go func() {
		defer e.waitGroup.Done()

		err := handler()
		if err != nil {
			e.errOnce.Do(func() {
				e.err = err
			})
			e.cancel()
		}
	}()
}

func (e *execution) wait() {
	e.waitGroup.Wait()
}

func (e *execution) runError() error {
	return e.err
}

type Conveyer struct {
	size int

	mu           sync.RWMutex
	chans        map[string]chan string
	decorators   []decorator
	multiplexers []multiplexer
	separators   []separator

	done     chan struct{}
	stopped  bool
	sendWg   sync.WaitGroup
	stopOnce sync.Once
	closed   bool
}

func New(size int) *Conveyer {
	if size < 0 {
		size = 0
	}

	return &Conveyer{
		size:         size,
		mu:           sync.RWMutex{},
		chans:        make(map[string]chan string),
		decorators:   nil,
		multiplexers: nil,
		separators:   nil,
		done:         make(chan struct{}),
		stopped:      false,
		sendWg:       sync.WaitGroup{},
		stopOnce:     sync.Once{},
		closed:       false,
	}
}

func (c *Conveyer) RegisterDecorator(
	handler func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.ensureChanLocked(input)
	c.ensureChanLocked(output)

	c.decorators = append(c.decorators, decorator{
		handler: handler,
		input:   input,
		output:  output,
	})
}

func (c *Conveyer) ensureChanLocked(channelID string) {
	_, exists := c.chans[channelID]
	if exists {
		return
	}

	c.chans[channelID] = make(chan string, c.size)
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for _, input := range inputs {
		c.ensureChanLocked(input)
	}

	c.ensureChanLocked(output)

	c.multiplexers = append(c.multiplexers, multiplexer{
		handler: handler,
		inputs:  append([]string(nil), inputs...),
		output:  output,
	})
}

func (c *Conveyer) RegisterSeparator(
	handler func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.ensureChanLocked(input)

	for _, output := range outputs {
		c.ensureChanLocked(output)
	}

	c.separators = append(c.separators, separator{
		handler: handler,
		input:   input,
		outputs: append([]string(nil), outputs...),
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	run := &execution{
		cancel:    cancel,
		waitGroup: sync.WaitGroup{},
		errOnce:   sync.Once{},
		err:       nil,
	}

	for _, handler := range c.buildHandlers(runCtx) {
		run.start(handler)
	}

	<-runCtx.Done()

	cancel()
	c.stop()
	c.sendWg.Wait()
	run.wait()
	c.closeChannels()

	return run.runError()
}

func (c *Conveyer) buildHandlers(runCtx context.Context) []func() error {
	channels := c.snapshotChannels()
	decorators := c.decoratorHandlers(runCtx, channels)
	multiplexers := c.multiplexerHandlers(runCtx, channels)
	separators := c.separatorHandlers(runCtx, channels)

	handlers := make(
		[]func() error,
		0,
		len(decorators)+len(multiplexers)+len(separators),
	)
	handlers = append(handlers, decorators...)
	handlers = append(handlers, multiplexers...)
	handlers = append(handlers, separators...)

	return handlers
}

func (c *Conveyer) snapshotChannels() map[string]chan string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	channels := make(map[string]chan string, len(c.chans))
	for id, channel := range c.chans {
		channels[id] = channel
	}

	return channels
}

func (c *Conveyer) decoratorHandlers(
	runCtx context.Context,
	channels map[string]chan string,
) []func() error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	handlers := make([]func() error, 0, len(c.decorators))

	for _, item := range c.decorators {
		handlers = append(handlers, func() error {
			return item.handler(runCtx, channels[item.input], channels[item.output])
		})
	}

	return handlers
}

func (c *Conveyer) multiplexerHandlers(
	runCtx context.Context,
	channels map[string]chan string,
) []func() error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	handlers := make([]func() error, 0, len(c.multiplexers))

	for _, item := range c.multiplexers {
		inputs := make([]chan string, len(item.inputs))
		for index, id := range item.inputs {
			inputs[index] = channels[id]
		}

		handlers = append(handlers, func() error {
			return item.handler(runCtx, inputs, channels[item.output])
		})
	}

	return handlers
}

func (c *Conveyer) separatorHandlers(
	runCtx context.Context,
	channels map[string]chan string,
) []func() error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	handlers := make([]func() error, 0, len(c.separators))

	for _, item := range c.separators {
		outputs := make([]chan string, len(item.outputs))
		for index, id := range item.outputs {
			outputs[index] = channels[id]
		}

		handlers = append(handlers, func() error {
			return item.handler(runCtx, channels[item.input], outputs)
		})
	}

	return handlers
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.RLock()

	channel, exists := c.chans[input]
	if !exists {
		c.mu.RUnlock()

		return &chanNotFoundError{id: input}
	}

	if c.stopped {
		c.mu.RUnlock()

		return context.Canceled
	}

	c.sendWg.Add(1)
	done := c.done
	c.mu.RUnlock()

	defer c.sendWg.Done()

	select {
	case channel <- data:
		return nil
	case <-done:
		return context.Canceled
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()

	channel, exists := c.chans[output]
	c.mu.RUnlock()

	if !exists {
		return "", &chanNotFoundError{id: output}
	}

	data, opened := <-channel
	if !opened {
		return "undefined", nil
	}

	return data, nil
}

func (c *Conveyer) closeChannels() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return
	}

	c.closed = true

	for _, channel := range c.chans {
		close(channel)
	}
}

func (c *Conveyer) stop() {
	c.stopOnce.Do(func() {
		c.mu.Lock()
		c.stopped = true
		c.mu.Unlock()

		close(c.done)
	})
}
