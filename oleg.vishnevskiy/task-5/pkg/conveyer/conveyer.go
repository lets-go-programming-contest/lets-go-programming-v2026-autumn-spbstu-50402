package conveyer

import (
	"context"
	"errors"
	"sync"
)

type Conveyer interface {
	RegisterDecorator(
		fn func(ctx context.Context, input chan string, output chan string) error,
		input string,
		output string,
	)
	RegisterMultiplexer(
		fn func(ctx context.Context, inputs []chan string, output chan string) error,
		inputs []string,
		output string,
	)
	RegisterSeparator(
		fn func(ctx context.Context, input chan string, outputs []chan string) error,
		input string,
		outputs []string,
	)
	Run(ctx context.Context) error
	Send(input string, data string) error
	Recv(output string) (string, error)
}

var ErrChanNotFound = errors.New("chan not found")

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
	mu sync.RWMutex

	chans   map[string]chan string
	outputs map[string]chan string

	decorators   []decorator
	multiplexers []multiplexer
	separators   []separator

	done    chan struct{}
	errChan chan error
	wg      sync.WaitGroup
	ctx context.Context
}

func New(size int) Conveyer {
	return &conveyer{
		chans:   make(map[string]chan string),
		outputs: make(map[string]chan string),
		done:    make(chan struct{}),
		errChan: make(chan error, 1),
		ctx:     context.Background(),
	}
}

func (c *conveyer) getChan(id string, size int) chan string {
	if ch, ok := c.chans[id]; ok {
		return ch
	}
	ch := make(chan string, size)
	c.chans[id] = ch
	return ch
}

func (c *conveyer) RegisterDecorator(
	fn func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	c.mu.Lock()
	c.getChan(input, 0)
	c.getChan(output, 0)
	c.decorators = append(c.decorators, decorator{fn: fn, input: input, output: output})
	c.mu.Unlock()
}

func (c *conveyer) RegisterMultiplexer(fn func(ctx context.Context, inputs []chan string, output chan string) error, inputs []string, output string) {
	c.mu.Lock()
	for _, in := range inputs {
		c.getChan(in, 0)
	}
	c.getChan(output, 0)
	c.multiplexers = append(c.multiplexers, multiplexer{fn: fn, inputs: inputs, output: output})
	c.mu.Unlock()
}

func (c *conveyer) RegisterSeparator(fn func(ctx context.Context, input chan string, outputs []chan string) error, input string, outputs []string) {
	c.mu.Lock()
	c.getChan(input, 0)
	for _, out := range outputs {
		c.getChan(out, 0)
	}
	c.separators = append(c.separators, separator{fn: fn, input: input, outputs: outputs})
	c.mu.Unlock()
}

func (c *conveyer) runDecorator(ctx context.Context, cancel context.CancelFunc, d decorator) {
	err := d.fn(ctx, c.chans[d.input], c.chans[d.output])
	if err != nil {
		select {
		case c.errChan <- err:
			cancel()
		default:
		}
	}
	c.wg.Done()
}

func (c *conveyer) runMultiplexer(ctx context.Context, cancel context.CancelFunc, m multiplexer) {
	inputs := make([]chan string, len(m.inputs))
	for i, id := range m.inputs {
		inputs[i] = c.chans[id]
	}
	err := m.fn(ctx, inputs, c.chans[m.output])
	if err != nil {
		select {
		case c.errChan <- err:
			cancel()
		default:
		}
	}
	c.wg.Done()
}

func (c *conveyer) runSeparator(ctx context.Context, cancel context.CancelFunc, s separator) {
	outputs := make([]chan string, len(s.outputs))
	for i, id := range s.outputs {
		outputs[i] = c.chans[id]
	}
	err := s.fn(ctx, c.chans[s.input], outputs)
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

	c.mu.Lock()
	c.ctx = runCtx
	c.mu.Unlock()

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
	ch, ok := c.chans[input]
	c.mu.RUnlock()

	if !ok {
		return ErrChanNotFound
	}

	ch <- data
	return nil
}

func forwardChan(ctx context.Context, src chan string, dst chan string) {
	for {
		select {
		case <-ctx.Done():
			return
		case v, ok := <-src:
			if !ok {
				close(dst)
				return
			}
			select {
			case <-ctx.Done():
				return
			case dst <- v:
			}
		}
	}
}

func (c *conveyer) Recv(output string) (string, error) {
	c.mu.Lock()

	ch, ok := c.chans[output]
	if !ok {
		c.mu.Unlock()
		return "", ErrChanNotFound
	}

	outCh, ok := c.outputs[output]
	if !ok {
		outCh = make(chan string, 100)
		c.outputs[output] = outCh
		
		ctx := c.ctx
		if ctx == nil {
			ctx = context.Background()
		}

		go forwardChan(ctx, ch, outCh)
	}
	c.mu.Unlock()

	val, ok := <-outCh
	if !ok {
		return "undefined", nil
	}
	return val, nil
}
