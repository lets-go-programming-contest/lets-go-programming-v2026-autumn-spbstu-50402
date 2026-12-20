package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var (
	ErrAlreadyStarted  = errors.New("conveyer: already started")
	ErrConveyerStopped = errors.New("conveyer: stopped")
)

type handlerFunc func(ctx context.Context, inputs []chan string, outputs []chan string) error

type handlerEntry struct {
	fn      handlerFunc
	inputs  []string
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

	mu       sync.RWMutex
	chans    map[string]chan string
	handlers []handlerEntry

	done    chan struct{}
	stopped bool
	closed  bool
	started bool
}

func New(size int) *Conveyer {
	if size < 0 {
		size = 0
	}

	return &Conveyer{
		size:     size,
		mu:       sync.RWMutex{},
		chans:    make(map[string]chan string),
		handlers: nil,
		done:     make(chan struct{}),
		stopped:  false,
		closed:   false,
		started:  false,
	}
}

func (c *Conveyer) register(handler handlerFunc, inputs, outputs []string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for _, id := range inputs {
		c.ensureChanLocked(id)
	}

	for _, id := range outputs {
		c.ensureChanLocked(id)
	}

	c.handlers = append(c.handlers, handlerEntry{
		fn:      handler,
		inputs:  append([]string(nil), inputs...),
		outputs: append([]string(nil), outputs...),
	})
}

func (c *Conveyer) ensureChanLocked(channelID string) {
	if _, exists := c.chans[channelID]; exists {
		return
	}

	c.chans[channelID] = make(chan string, c.size)
}

func (c *Conveyer) RegisterDecorator(
	handler func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	c.register(
		func(ctx context.Context, ins, outs []chan string) error {
			return handler(ctx, ins[0], outs[0])
		},
		[]string{input},
		[]string{output},
	)
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	c.register(
		func(ctx context.Context, ins, outs []chan string) error {
			return handler(ctx, ins, outs[0])
		},
		inputs,
		[]string{output},
	)
}

func (c *Conveyer) RegisterSeparator(
	handler func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	c.register(
		func(ctx context.Context, ins, outs []chan string) error {
			return handler(ctx, ins[0], outs)
		},
		[]string{input},
		outputs,
	)
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()
	if c.started {
		c.mu.Unlock()

		return ErrAlreadyStarted
	}

	c.started = true
	c.mu.Unlock()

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
	run.wait()
	c.closeChannels()

	return run.runError()
}

func (c *Conveyer) buildHandlers(runCtx context.Context) []func() error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	channels := make(map[string]chan string, len(c.chans))
	for id, ch := range c.chans {
		channels[id] = ch
	}

	handlers := make([]func() error, 0, len(c.handlers))
	for _, entry := range c.handlers {
		inputs := make([]chan string, len(entry.inputs))
		for i, id := range entry.inputs {
			inputs[i] = channels[id]
		}

		outputs := make([]chan string, len(entry.outputs))
		for i, id := range entry.outputs {
			outputs[i] = channels[id]
		}

		handler := entry.fn

		handlers = append(handlers, func() error {
			return handler(runCtx, inputs, outputs)
		})
	}

	return handlers
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	channel, exists := c.chans[input]
	if !exists {
		return &chanNotFoundError{id: input}
	}

	if c.stopped {
		return ErrConveyerStopped
	}

	select {
	case channel <- data:
		return nil
	case <-c.done:
		return ErrConveyerStopped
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
	close(c.done)

	c.mu.Lock()
	c.stopped = true
	c.mu.Unlock()
}
