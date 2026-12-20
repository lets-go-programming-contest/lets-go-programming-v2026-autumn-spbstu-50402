package conveyer

import (
	"context"
	"errors"
	"sync"
)

const Undefined = "undefined"

var (
	errChanNotFound    = errors.New("chan not found")
	errConveyerStopped = errors.New("conveyer stopped")
	errNilContext      = errors.New("nil context")
)

type handlerFunc func(context.Context) error

type Pipeline struct {
	size       int
	mu         sync.RWMutex
	channels   map[string]chan string
	handlers   []handlerFunc
	runStarted bool
	runDone    chan struct{}
	runErr     error
	sendMu     sync.RWMutex
	stop       chan struct{}
	stopOnce   sync.Once
}

func New(size int) *Pipeline {
	if size < 0 {
		size = 0
	}

	return &Pipeline{
		size:       size,
		mu:         sync.RWMutex{},
		channels:   make(map[string]chan string),
		handlers:   []handlerFunc{},
		runStarted: false,
		runDone:    make(chan struct{}),
		runErr:     nil,
		sendMu:     sync.RWMutex{},
		stop:       make(chan struct{}),
		stopOnce:   sync.Once{},
	}
}

type decoratorFunc func(ctx context.Context, input chan string, output chan string) error

func (p *Pipeline) RegisterDecorator(handler decoratorFunc, input string, output string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.runStarted {
		return
	}

	inputChannel := p.getOrCreateLocked(input)
	outputChannel := p.getOrCreateLocked(output)

	p.handlers = append(
		p.handlers, func(ctx context.Context) error {
			return handler(ctx, inputChannel, outputChannel)
		},
	)
}

type multiplexerFunc func(ctx context.Context, input []chan string, output chan string) error

func (p *Pipeline) RegisterMultiplexer(handler multiplexerFunc, inputs []string, output string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.runStarted {
		return
	}

	inputChannels := make([]chan string, 0, len(inputs))
	for _, input := range inputs {
		inputChannels = append(inputChannels, p.getOrCreateLocked(input))
	}

	outputChannel := p.getOrCreateLocked(output)
	p.handlers = append(
		p.handlers, func(ctx context.Context) error {
			return handler(ctx, inputChannels, outputChannel)
		},
	)
}

type separatorFunc func(ctx context.Context, input chan string, outputs []chan string) error

func (p *Pipeline) RegisterSeparator(handler separatorFunc, input string, outputs []string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.runStarted {
		return
	}

	inputChannel := p.getOrCreateLocked(input)
	outputChannels := make([]chan string, 0, len(outputs))

	for _, output := range outputs {
		outputChannels = append(outputChannels, p.getOrCreateLocked(output))
	}

	p.handlers = append(
		p.handlers, func(ctx context.Context) error {
			return handler(ctx, inputChannel, outputChannels)
		},
	)
}

func (p *Pipeline) Run(ctx context.Context) error {
	if ctx == nil {
		return errNilContext
	}

	p.mu.Lock()
	if p.runStarted {
		done := p.runDone
		p.mu.Unlock()

		<-done

		p.mu.RLock()
		err := p.runErr
		p.mu.RUnlock()

		return err
	}

	p.runStarted = true
	p.mu.Unlock()

	runErr := p.run(ctx, p.handlers)

	p.mu.Lock()
	p.runErr = runErr
	close(p.runDone)
	p.mu.Unlock()

	return runErr
}

func (p *Pipeline) run(ctx context.Context, handlers []handlerFunc) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	errs := make(chan error, len(handlers))

	var waitGroup sync.WaitGroup

	waitGroup.Add(len(handlers))

	for _, handler := range handlers {
		go func(h handlerFunc) {
			defer waitGroup.Done()

			if err := h(runCtx); err != nil {
				errs <- err
			}
		}(handler)
	}

	var runErr error
	select {
	case <-ctx.Done():
	case runErr = <-errs:
	}

	cancel()
	p.stopOnce.Do(
		func() {
			close(p.stop)
		},
	)

	waitGroup.Wait()
	p.closeChannels()

	return runErr
}

func (p *Pipeline) closeChannels() {
	p.sendMu.Lock()
	defer p.sendMu.Unlock()

	p.mu.Lock()
	defer p.mu.Unlock()

	for _, channel := range p.channels {
		close(channel)
	}
}

func (p *Pipeline) Send(input string, data string) error {
	p.sendMu.RLock()
	defer p.sendMu.RUnlock()

	channel, found := p.lookup(input)
	if !found {
		return errChanNotFound
	}

	select {
	case <-p.stop:
		return errConveyerStopped
	default:
	}

	select {
	case channel <- data:
		return nil
	case <-p.stop:
		return errConveyerStopped
	}
}

func (p *Pipeline) Recv(output string) (string, error) {
	channel, found := p.lookup(output)
	if !found {
		return "", errChanNotFound
	}

	data, received := <-channel
	if !received {
		return Undefined, nil
	}

	return data, nil
}

func (p *Pipeline) getOrCreateLocked(name string) chan string {
	if channel, ok := p.channels[name]; ok {
		return channel
	}

	channel := make(chan string, p.size)
	p.channels[name] = channel

	return channel
}

func (p *Pipeline) lookup(name string) (chan string, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	channel, ok := p.channels[name]

	return channel, ok
}
