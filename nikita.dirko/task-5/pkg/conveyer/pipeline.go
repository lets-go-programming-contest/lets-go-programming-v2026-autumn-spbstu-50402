package conveyer

import (
	"context"
	"errors"
	"sync"
)

const Undefined = "undefined"

var errChanNotFound = errors.New("chan not found")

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

