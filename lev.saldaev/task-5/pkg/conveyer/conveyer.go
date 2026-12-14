package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

const stopGracePeriod = 100 * time.Millisecond

var (
	errAlreadyRunning      = errors.New("conveyer is already running")
	errChanNotFound        = errors.New("chan not found")
	errHandlerPanic        = errors.New("handler panic")
	errSendToClosedChannel = errors.New("send to closed channel")
)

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
		mu:       sync.Mutex{},
		size:     size,
		chans:    make(map[string]chan string),
		handlers: nil,
		running:  false,
	}
}

func (c *Conveyer) RegisterDecorator(
	handlerFunc func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.ensureChanLocked(input)
	c.ensureChanLocked(output)
	c.handlers = append(c.handlers, handler{
		kind:        decoratorKind,
		decorator:   handlerFunc,
		multiplexer: nil,
		separator:   nil,
		inputs:      []string{input},
		outputs:     []string{output},
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handlerFunc func(ctx context.Context, inputs []chan string, output chan string) error,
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
		decorator:   nil,
		multiplexer: handlerFunc,
		separator:   nil,
		inputs:      append([]string(nil), inputs...),
		outputs:     []string{output},
	})
}

func (c *Conveyer) RegisterSeparator(
	handlerFunc func(ctx context.Context, input chan string, outputs []chan string) error,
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
		kind:        separatorKind,
		decorator:   nil,
		multiplexer: nil,
		separator:   handlerFunc,
		inputs:      []string{input},
		outputs:     append([]string(nil), outputs...),
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	runners, chans, err := c.prepareRun()
	if err != nil {
		return err
	}

	errCh := make(chan error, len(runners))
	waitGroup := startRunners(runCtx, runners, errCh)

	done := make(chan struct{})
	go func() {
		waitGroup.Wait()
		close(done)
	}()

	runErr := waitForStop(ctx, errCh, done)

	cancel()
	waitOrClose(done, chans)
	closeAll(chans)

	if isContextCancellation(runErr, ctx) {
		runErr = nil
	}

	return runErr
}

func (c *Conveyer) prepareRun() ([]func(context.Context) error, []chan string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.running {
		return nil, nil, errAlreadyRunning
	}

	c.running = true

	runners := c.runnersLocked()

	chans := make([]chan string, 0, len(c.chans))
	for _, channel := range c.chans {
		chans = append(chans, channel)
	}

	return runners, chans, nil
}

func startRunners(
	ctx context.Context,
	runners []func(context.Context) error,
	errCh chan error,
) *sync.WaitGroup {
	var waitGroup sync.WaitGroup

	for _, runner := range runners {
		waitGroup.Add(1)

		go func(runner func(context.Context) error) {
			defer waitGroup.Done()
			defer reportPanic(errCh)

			if err := runner(ctx); err != nil {
				select {
				case errCh <- err:
				default:
				}
			}
		}(runner)
	}

	return &waitGroup
}

func reportPanic(errCh chan error) {
	if recovered := recover(); recovered != nil {
		select {
		case errCh <- fmt.Errorf("%w: %v", errHandlerPanic, recovered):
		default:
		}
	}
}

func waitForStop(ctx context.Context, errCh <-chan error, done <-chan struct{}) error {
	select {
	case <-ctx.Done():
		return nil
	case err := <-errCh:
		return err
	case <-done:
		return nil
	}
}

func isContextCancellation(runErr error, ctx context.Context) bool {
	return runErr != nil && ctx.Err() != nil && isCancellationError(runErr)
}

func isCancellationError(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

func (c *Conveyer) Send(input string, data string) (err error) {
	c.mu.Lock()
	channel, found := c.chans[input]
	c.mu.Unlock()

	if !found {
		return errChanNotFound
	}

	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("%w %q: %v", errSendToClosedChannel, input, recovered)
		}
	}()

	channel <- data

	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.Lock()
	channel, found := c.chans[output]
	c.mu.Unlock()

	if !found {
		return "", errChanNotFound
	}

	data, ok := <-channel
	if !ok {
		return "undefined", nil
	}

	return data, nil
}

func (c *Conveyer) ensureChanLocked(id string) {
	if _, exists := c.chans[id]; exists {
		return
	}

	c.chans[id] = make(chan string, c.size)
}

func (c *Conveyer) runnersLocked() []func(context.Context) error {
	runners := make([]func(context.Context) error, 0, len(c.handlers))

	for _, registeredHandler := range c.handlers {
		switch registeredHandler.kind {
		case decoratorKind:
			decoratorFunc := registeredHandler.decorator
			input := c.chans[registeredHandler.inputs[0]]
			output := c.chans[registeredHandler.outputs[0]]

			runners = append(runners, func(ctx context.Context) error {
				return decoratorFunc(ctx, input, output)
			})
		case multiplexerKind:
			multiplexerFunc := registeredHandler.multiplexer

			inputs := make([]chan string, 0, len(registeredHandler.inputs))
			for _, id := range registeredHandler.inputs {
				inputs = append(inputs, c.chans[id])
			}

			output := c.chans[registeredHandler.outputs[0]]

			runners = append(runners, func(ctx context.Context) error {
				return multiplexerFunc(ctx, inputs, output)
			})
		case separatorKind:
			separatorFunc := registeredHandler.separator
			input := c.chans[registeredHandler.inputs[0]]

			outputs := make([]chan string, 0, len(registeredHandler.outputs))
			for _, id := range registeredHandler.outputs {
				outputs = append(outputs, c.chans[id])
			}

			runners = append(runners, func(ctx context.Context) error {
				return separatorFunc(ctx, input, outputs)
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
