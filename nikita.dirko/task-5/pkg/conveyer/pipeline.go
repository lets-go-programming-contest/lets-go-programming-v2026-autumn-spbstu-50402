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
)

var _ conveyer = (*Pipeline)(nil)

type handlerFunc func(context.Context) error

type Pipeline struct {
	size int

	mu       sync.RWMutex
	channels map[string]chan string
	handlers []handlerFunc

	stop     chan struct{}
	stopOnce sync.Once
}

func New(size int) *Pipeline {
	return &Pipeline{
		size:     size,
		mu:       sync.RWMutex{},
		channels: make(map[string]chan string),
		handlers: nil,
		stop:     make(chan struct{}),
		stopOnce: sync.Once{},
	}
}

func (p *Pipeline) RegisterDecorator(
	handler func(ctx context.Context, input chan string, output chan string) error, input string, output string,
) {
	inputChannel := p.getOrCreate(input)
	out := p.getOrCreate(output)

	p.register(
		func(ctx context.Context) error {
			return handler(ctx, inputChannel, out)
		},
	)
}

func (p *Pipeline) RegisterMultiplexer(
	handler func(
		ctx context.Context, inputs []chan string, output chan string,
	) error, inputs []string, output string,
) {
	inputChannels := make([]chan string, 0, len(inputs))

	for _, input := range inputs {
		inputChannels = append(inputChannels, p.getOrCreate(input))
	}

	out := p.getOrCreate(output)

	p.register(
		func(ctx context.Context) error {
			return handler(ctx, inputChannels, out)
		},
	)
}

func (p *Pipeline) RegisterSeparator(
	handler func(ctx context.Context, input chan string, outputs []chan string) error, input string, outputs []string,
) {
	inputChannel := p.getOrCreate(input)

	out := make([]chan string, 0, len(outputs))

	for _, output := range outputs {
		out = append(out, p.getOrCreate(output))
	}

	p.register(
		func(ctx context.Context) error {
			return handler(ctx, inputChannel, out)
		},
	)
}

func (p *Pipeline) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	p.mu.RLock()
	handlers := make([]handlerFunc, len(p.handlers))
	copy(handlers, p.handlers)
	p.mu.RUnlock()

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

	p.mu.Lock()
	for _, ch := range p.channels {
		closeSafely(ch)
	}
	p.mu.Unlock()

	return runErr
}

func (p *Pipeline) Send(input string, data string) (err error) {
	channel, found := p.lookup(input)
	if !found {
		return errChanNotFound
	}

	select {
	case <-p.stop:
		return errConveyerStopped
	default:
	}

	defer func() {
		if recover() != nil {
			err = errConveyerStopped
		}
	}()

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

func (p *Pipeline) getOrCreate(name string) chan string {
	p.mu.Lock()
	defer p.mu.Unlock()

	if ch, ok := p.channels[name]; ok {
		return ch
	}

	ch := make(chan string, p.size)
	p.channels[name] = ch

	return ch
}

func (p *Pipeline) register(handler handlerFunc) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.handlers = append(p.handlers, handler)
}

func (p *Pipeline) lookup(name string) (chan string, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	ch, ok := p.channels[name]

	return ch, ok
}

func closeSafely(ch chan string) {
	defer func() {
		_ = recover()
	}()

	close(ch)
}
