package conveyer

import (
	"context"
	"fmt"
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

func (c *Conveyer) Send(input string, data string) error {
	c.mu.RLock()
	ch, ok := c.chans[input]
	if !ok {
		c.mu.RUnlock()
		return fmt.Errorf("conveyer: chan not found: %q", input)
	}
	if c.stopped {
		c.mu.RUnlock()
		return context.Canceled
	}
	c.sendWg.Add(1)
	ctx := c.ctx
	done := c.done
	c.mu.RUnlock()

	defer c.sendWg.Done()

	select {
	case ch <- data:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-done:
		return context.Canceled
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	ch, ok := c.chans[output]
	c.mu.RUnlock()

	if !ok {
		return "", fmt.Errorf("conveyer: chan not found: %q", output)
	}
	data, ok := <-ch
	if !ok {
		return "undefined", nil
	}
	return data, nil
}
