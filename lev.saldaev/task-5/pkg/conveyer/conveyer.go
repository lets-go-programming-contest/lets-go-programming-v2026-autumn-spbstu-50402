package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var (
	errAlreadyRunning      = errors.New("conveyer is already running")
	errChanNotFound        = errors.New("chan not found")
	errHandlerPanic        = errors.New("handler panic")
	errSendToClosedChannel = errors.New("send to closed channel")
)

type handler interface {
	run(ctx context.Context) error
}

type handlerFunc func(ctx context.Context) error

func (f handlerFunc) run(ctx context.Context) error {
	return f(ctx)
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
	handlerFunction func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inputChan := c.ensureChanLocked(input)
	outputChan := c.ensureChanLocked(output)

	c.handlers = append(c.handlers, handlerFunc(func(ctx context.Context) error {
		return handlerFunction(ctx, inputChan, outputChan)
	}))
}

func (c *Conveyer) RegisterMultiplexer(
	handlerFunction func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inputChans := make([]chan string, 0, len(inputs))
	for _, input := range inputs {
		inputChans = append(inputChans, c.ensureChanLocked(input))
	}

	outputChan := c.ensureChanLocked(output)

	c.handlers = append(c.handlers, handlerFunc(func(ctx context.Context) error {
		return handlerFunction(ctx, inputChans, outputChan)
	}))
}

func (c *Conveyer) RegisterSeparator(
	handlerFunction func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inputChan := c.ensureChanLocked(input)

	outputChans := make([]chan string, 0, len(outputs))
	for _, output := range outputs {
		outputChans = append(outputChans, c.ensureChanLocked(output))
	}

	c.handlers = append(c.handlers, handlerFunc(func(ctx context.Context) error {
		return handlerFunction(ctx, inputChan, outputChans)
	}))
}

func (c *Conveyer) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	handlers, chans, err := c.prepareRun()
	if err != nil {
		return err
	}

	errCh := make(chan error, len(handlers))
	waitGroup := startHandlers(runCtx, handlers, errCh)

	done := make(chan struct{})
	go func() {
		waitGroup.Wait()
		close(done)
	}()

	runErr := waitForStop(ctx, errCh, done)

	cancel()
	<-done
	closeAll(chans)

	if isContextCancellation(runErr, ctx) {
		runErr = nil
	}

	return runErr
}

func (c *Conveyer) prepareRun() ([]handler, []chan string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.running {
		return nil, nil, errAlreadyRunning
	}

	c.running = true

	handlers := append([]handler(nil), c.handlers...)

	chans := make([]chan string, 0, len(c.chans))
	for _, channel := range c.chans {
		chans = append(chans, channel)
	}

	return handlers, chans, nil
}

func startHandlers(
	ctx context.Context,
	handlers []handler,
	errCh chan error,
) *sync.WaitGroup {
	var waitGroup sync.WaitGroup

	for _, currentHandler := range handlers {
		waitGroup.Add(1)

		go func(currentHandler handler) {
			defer waitGroup.Done()
			defer reportPanic(errCh)

			if err := currentHandler.run(ctx); err != nil {
				select {
				case errCh <- err:
				default:
				}
			}
		}(currentHandler)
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

func (c *Conveyer) ensureChanLocked(channelID string) chan string {
	if channel, exists := c.chans[channelID]; exists {
		return channel
	}

	channel := make(chan string, c.size)
	c.chans[channelID] = channel

	return channel
}

func closeAll(chans []chan string) {
	for _, channel := range chans {
		close(channel)
	}
}
