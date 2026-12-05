package conveyer

import (
	"context"
	"sync"
)

type decoratorFunc func(ctx context.Context, input chan string, output chan string) error
type multiplexerFunc func(ctx context.Context, inputs []chan string, output chan string) error
type separatorFunc func(ctx context.Context, input chan string, outputs []chan string) error

type decorator struct {
	fn     decoratorFunc
	input  string
	output string
}

type multiplexer struct {
	fn     multiplexerFunc
	inputs []string
	output string
}

type separator struct {
	fn      separatorFunc
	input   string
	outputs []string
}

type Conveyer struct {
	size int

	mu           sync.RWMutex
	chans        map[string]chan string
	decorators   []decorator
	multiplexers []multiplexer
	separators   []separator

	ctx context.Context

	done    chan struct{}
	stopped bool
	sendWg  sync.WaitGroup
}

func New(size int) *Conveyer {
	if size < 0 {
		size = 0
	}
	return &Conveyer{
		size:  size,
		chans: make(map[string]chan string),
		ctx:   context.Background(),
		done:  make(chan struct{}),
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

	c.decorators = append(c.decorators, decorator{
		fn:     fn,
		input:  input,
		output: output,
	})
}

func (c *Conveyer) ensureChanLocked(id string) chan string {
	ch, ok := c.chans[id]
	if !ok {
		ch = make(chan string, c.size)
		c.chans[id] = ch
	}
	return ch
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

	c.multiplexers = append(c.multiplexers, multiplexer{
		fn:     fn,
		inputs: append([]string(nil), inputs...),
		output: output,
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

	c.separators = append(c.separators, separator{
		fn:      fn,
		input:   input,
		outputs: append([]string(nil), outputs...),
	})
}
