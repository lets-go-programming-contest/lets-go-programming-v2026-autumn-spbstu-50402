package conveyer

import (
	"context"
	"errors"
	"sync"
)

type Conveyer interface {
	RegisterDecorator(
		handlerFunc func(ctx context.Context, input chan string, output chan string) error,
		input string,
		output string,
	)
	RegisterMultiplexer(
		handlerFunc func(ctx context.Context, inputs []chan string, output chan string) error,
		inputs []string,
		output string,
	)
	RegisterSeparator(
		handlerFunc func(ctx context.Context, input chan string, outputs []chan string) error,
		input string,
		outputs []string,
	)
	Run(ctx context.Context) error
	Send(input string, data string) error
	Recv(output string) (string, error)
}

var ErrChanNotFound = errors.New("chan not found")

const defaultOutputBufferSize = 100

type decorator struct {
	fn     func(context.Context, chan string, chan string) error
	input  string
	output string
}

type multiplexer struct {
	fn     func(context.Context, []chan string, chan string) error
	inputs []string
	output string
}

type separator struct {
	fn      func(context.Context, chan string, []chan string) error
	input   string
	outputs []string
}

type conveyer struct {
	mu   sync.RWMutex
	size int

	chans   map[string]chan string
	outputs map[string]chan string

	decorators   []decorator
	multiplexers []multiplexer
	separators   []separator

	done    chan struct{}
	errChan chan error
	wg      sync.WaitGroup
}

func New(size int) *conveyer {
	return &conveyer{
		mu:           sync.RWMutex{},
		size:         size,
		chans:        make(map[string]chan string),
		outputs:      make(map[string]chan string),
		decorators:   make([]decorator, 0),
		multiplexers: make([]multiplexer, 0),
		separators:   make([]separator, 0),
		done:         make(chan struct{}),
		errChan:      make(chan error, 1),
		wg:           sync.WaitGroup{},
	}
}

func (c *conveyer) getChan(id string, size int) {
	if _, exists := c.chans[id]; exists {
		return
	}

	c.chans[id] = make(chan string, size)
}

func (c *conveyer) RegisterDecorator(
	handlerFunc func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	c.mu.Lock()

	c.getChan(input, c.size)
	c.getChan(output, c.size)

	c.decorators = append(c.decorators, decorator{fn: handlerFunc, input: input, output: output})

	c.mu.Unlock()
}

func (c *conveyer) RegisterMultiplexer(
	handlerFunc func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	c.mu.Lock()

	for _, in := range inputs {
		c.getChan(in, c.size)
	}

	c.getChan(output, c.size)

	c.multiplexers = append(c.multiplexers, multiplexer{fn: handlerFunc, inputs: inputs, output: output})

	c.mu.Unlock()
}

func (c *conveyer) RegisterSeparator(
	handlerFunc func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	c.mu.Lock()

	c.getChan(input, c.size)

	for _, out := range outputs {
		c.getChan(out, c.size)
	}

	c.separators = append(c.separators, separator{fn: handlerFunc, input: input, outputs: outputs})

	c.mu.Unlock()
}

func (c *conveyer) runDecorator(
	ctx context.Context,
	cancel context.CancelFunc,
	decoratorItem decorator,
) {
	err := decoratorItem.fn(ctx, c.chans[decoratorItem.input], c.chans[decoratorItem.output])
	if err != nil {
		select {
		case c.errChan <- err:
			cancel()
		default:
		}
	}

	c.wg.Done()
}

func (c *conveyer) runMultiplexer(
	ctx context.Context,
	cancel context.CancelFunc,
	multiplexerItem multiplexer,
) {
	inputs := make([]chan string, len(multiplexerItem.inputs))

	for i, id := range multiplexerItem.inputs {
		inputs[i] = c.chans[id]
	}

	err := multiplexerItem.fn(ctx, inputs, c.chans[multiplexerItem.output])
	if err != nil {
		select {
		case c.errChan <- err:
			cancel()
		default:
		}
	}

	c.wg.Done()
}

func (c *conveyer) runSeparator(
	ctx context.Context,
	cancel context.CancelFunc,
	separatorItem separator,
) {
	outputs := make([]chan string, len(separatorItem.outputs))

	for i, id := range separatorItem.outputs {
		outputs[i] = c.chans[id]
	}

	err := separatorItem.fn(ctx, c.chans[separatorItem.input], outputs)
	if err != nil {
		select {
		case c.errChan <- err:
			cancel()
		default:
		}
	}

	c.wg.Done()
}

func (c *conveyer) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)

	c.mu.RLock()

	for _, d := range c.decorators {
		c.wg.Add(1)

		go c.runDecorator(runCtx, cancel, d)
	}

	for _, m := range c.multiplexers {
		c.wg.Add(1)

		go c.runMultiplexer(runCtx, cancel, m)
	}

	for _, s := range c.separators {
		c.wg.Add(1)

		go c.runSeparator(runCtx, cancel, s)
	}

	c.mu.RUnlock()

	var err error

	select {
	case err = <-c.errChan:
		cancel()
	case <-runCtx.Done():
		err = nil
	}

	c.wg.Wait()

	c.mu.Lock()

	for _, ch := range c.chans {
		close(ch)
	}

	c.mu.Unlock()

	cancel()

	return err
}

func (c *conveyer) Send(input string, data string) error {
	c.mu.RLock()

	inputChan, exists := c.chans[input]

	c.mu.RUnlock()

	if !exists {
		return ErrChanNotFound
	}

	inputChan <- data

	return nil
}

func forwardChan(src chan string, dst chan string) {
	for val := range src {
		dst <- val
	}

	close(dst)
}

func (c *conveyer) Recv(output string) (string, error) {
	c.mu.Lock()

	outputChan, exists := c.chans[output]
	if !exists {
		c.mu.Unlock()

		return "", ErrChanNotFound
	}

	outChan, outExists := c.outputs[output]
	if !outExists {
		outChan = make(chan string, defaultOutputBufferSize)
		c.outputs[output] = outChan

		go forwardChan(outputChan, outChan)
	}

	c.mu.Unlock()

	val, ok := <-outChan
	if !ok {
		return "undefined", nil
	}

	return val, nil
}
