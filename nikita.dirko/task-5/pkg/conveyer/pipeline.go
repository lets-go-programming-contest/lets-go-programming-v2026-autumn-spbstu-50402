package conveyer

import (
	"context"
	"errors"
	"sync"
)

const Undefined = "undefined"

var errChanNotFound = errors.New("chan not found")

var _ conveyer = &Pipeline{}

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
		channels: make(map[string]chan string),
		stop:     make(chan struct{}),
	}
}

func (p *Pipeline) RegisterDecorator(fn func(ctx context.Context, input chan string, output chan string) error, input string, output string) {
	in := p.getOrCreate(input)
	out := p.getOrCreate(output)

	p.register(func(ctx context.Context) error {
		return fn(ctx, in, out)
	})
}

func (p *Pipeline) RegisterMultiplexer(fn func(ctx context.Context, inputs []chan string, output chan string) error, inputs []string, output string) {
	in := make([]chan string, 0, len(inputs))
	for _, input := range inputs {
		in = append(in, p.getOrCreate(input))
	}
	out := p.getOrCreate(output)

	p.register(func(ctx context.Context) error {
		return fn(ctx, in, out)
	})
}

func (p *Pipeline) RegisterSeparator(fn func(ctx context.Context, input chan string, outputs []chan string) error, input string, outputs []string) {
	in := p.getOrCreate(input)
	out := make([]chan string, 0, len(outputs))
	for _, output := range outputs {
		out = append(out, p.getOrCreate(output))
	}

	p.register(func(ctx context.Context) error {
		return fn(ctx, in, out)
	})
}

func (p *Pipeline) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	p.mu.RLock()
	handlers := make([]handlerFunc, len(p.handlers))
	copy(handlers, p.handlers)
	p.mu.RUnlock()

	errs := make(chan error, len(handlers))

	var wg sync.WaitGroup

	wg.Add(len(handlers))

	for _, handler := range handlers {
		go func(h handlerFunc) {
			defer wg.Done()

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

	p.stopOnce.Do(func() {
		close(p.stop)
	})

	wg.Wait()

	p.mu.Lock()
	for _, ch := range p.channels {
		closeSafely(ch)
	}
	p.mu.Unlock()

	return runErr
}

func (p *Pipeline) Send(input string, data string) (err error) {
	ch, ok := p.lookup(input)
	if !ok {
		return errChanNotFound
	}

	select {
	case <-p.stop:
		return errors.New("conveyer stopped")
	default:
	}

	defer func() {
		if recover() != nil {
			err = errors.New("conveyer stopped")
		}
	}()

	select {
	case ch <- data:
		return nil
	case <-p.stop:
		return errors.New("conveyer stopped")
	}
}

func (p *Pipeline) Recv(output string) (string, error) {
	ch, ok := p.lookup(output)
	if !ok {
		return "", errChanNotFound
	}

	data, ok := <-ch
	if !ok {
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
