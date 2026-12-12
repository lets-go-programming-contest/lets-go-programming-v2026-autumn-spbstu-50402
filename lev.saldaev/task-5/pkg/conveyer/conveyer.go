package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

const stopGracePeriod = 100 * time.Millisecond

type handlerKind int

const (
	decoratorKind handlerKind = iota
	multiplexerKind
	separatorKind
)

type handler struct {
	kind handlerKind

	decorator   func(ctx context.Context, input chan string, output chan string) error
	multiplexer func(ctx context.Context, inputs []chan string, output chan string) error
	separator   func(ctx context.Context, input chan string, outputs []chan string) error

	inputs  []string
	outputs []string
}

type Conveyer struct {
	mu sync.Mutex

	size     int
	chans    map[string]chan string
	handlers []handler
	running  bool
}

func New(size int) *Conveyer {
	if size < 0 {
		size = 0
	}

	return &Conveyer{
		size:  size,
		chans: make(map[string]chan string),
	}
}

func (c *Conveyer) RegisterDecorator(
	fn func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.ensureChanLocked(input)
	c.ensureChanLocked(output)
	c.handlers = append(c.handlers, handler{
		kind:      decoratorKind,
		decorator: fn,
		inputs:    []string{input},
		outputs:   []string{output},
	})
}

func (c *Conveyer) RegisterMultiplexer(
	fn func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for _, input := range inputs {
		c.ensureChanLocked(input)
	}
	c.ensureChanLocked(output)
	c.handlers = append(c.handlers, handler{
		kind:        multiplexerKind,
		multiplexer: fn,
		inputs:      append([]string(nil), inputs...),
		outputs:     []string{output},
	})
}

func (c *Conveyer) RegisterSeparator(
	fn func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.ensureChanLocked(input)
	for _, output := range outputs {
		c.ensureChanLocked(output)
	}
	c.handlers = append(c.handlers, handler{
		kind:      separatorKind,
		separator: fn,
		inputs:    []string{input},
		outputs:   append([]string(nil), outputs...),
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}

	c.mu.Lock()
	if c.running {
		c.mu.Unlock()

		return errors.New("conveyer is already running")
	}
	c.running = true

	runners := c.runnersLocked()
	chans := make([]chan string, 0, len(c.chans))
	for _, ch := range c.chans {
		chans = append(chans, ch)
	}
	c.mu.Unlock()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	errCh := make(chan error, len(runners))
	var wg sync.WaitGroup

	for _, run := range runners {
		wg.Add(1)

		go func(run func(context.Context) error) {
			defer wg.Done()
			defer func() {
				if recovered := recover(); recovered != nil {
					select {
					case errCh <- fmt.Errorf("handler panic: %v", recovered):
					default:
					}
				}
			}()

			if err := run(runCtx); err != nil {
				select {
				case errCh <- err:
				default:
				}
			}
		}(run)
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	var runErr error

	select {
	case <-ctx.Done():
	case err := <-errCh:
		runErr = err
	case <-done:
	}

	cancel()
	waitOrClose(done, chans)
	closeAll(chans)

	if runErr != nil && ctx.Err() != nil &&
		(errors.Is(runErr, context.Canceled) || errors.Is(runErr, context.DeadlineExceeded)) {
		runErr = nil
	}

	return runErr
}

func (c *Conveyer) Send(input string, data string) (err error) {
	c.mu.Lock()
	ch, ok := c.chans[input]
	c.mu.Unlock()

	if !ok {
		return errors.New("chan not found")
	}

	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("send to closed channel %q: %v", input, recovered)
		}
	}()

	ch <- data

	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.Lock()
	ch, ok := c.chans[output]
	c.mu.Unlock()

	if !ok {
		return "", errors.New("chan not found")
	}

	data, ok := <-ch
	if !ok {
		return "undefined", nil
	}

	return data, nil
}

func (c *Conveyer) ensureChanLocked(id string) chan string {
	if ch, ok := c.chans[id]; ok {
		return ch
	}

	ch := make(chan string, c.size)
	c.chans[id] = ch

	return ch
}

func (c *Conveyer) runnersLocked() []func(context.Context) error {
	runners := make([]func(context.Context) error, 0, len(c.handlers))

	for _, h := range c.handlers {
		switch h.kind {
		case decoratorKind:
			fn := h.decorator
			input := c.chans[h.inputs[0]]
			output := c.chans[h.outputs[0]]

			runners = append(runners, func(ctx context.Context) error {
				return fn(ctx, input, output)
			})
		case multiplexerKind:
			fn := h.multiplexer
			inputs := make([]chan string, 0, len(h.inputs))
			for _, id := range h.inputs {
				inputs = append(inputs, c.chans[id])
			}
			output := c.chans[h.outputs[0]]

			runners = append(runners, func(ctx context.Context) error {
				return fn(ctx, inputs, output)
			})
		case separatorKind:
			fn := h.separator
			input := c.chans[h.inputs[0]]
			outputs := make([]chan string, 0, len(h.outputs))
			for _, id := range h.outputs {
				outputs = append(outputs, c.chans[id])
			}

			runners = append(runners, func(ctx context.Context) error {
				return fn(ctx, input, outputs)
			})
		}
	}

	return runners
}

func waitOrClose(done <-chan struct{}, chans []chan string) {
	select {
	case <-done:
		return
	case <-time.After(stopGracePeriod):
	}

	closeAll(chans)

	select {
	case <-done:
	case <-time.After(stopGracePeriod):
	}
}

func closeAll(chans []chan string) {
	for _, ch := range chans {
		closeChan(ch)
	}
}

func closeChan(ch chan string) {
	defer func() {
		_ = recover()
	}()

	close(ch)
}
