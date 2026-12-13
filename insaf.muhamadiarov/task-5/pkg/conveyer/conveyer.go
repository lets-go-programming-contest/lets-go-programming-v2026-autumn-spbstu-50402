package conveyer

import (
	"context"
	"sync"
)

type (
	Decorator 	func(ctx context.Context, input chan string, output chan string) error
	Multiplexer func(ctx context.Context, input []chan string, output chan string) error
	Seporator 	func(ctx context.Context, input chan string, outputs []chan string) error
	Handler 		func(ctx context.Context) error
)

type Conveyer struct {
	size 			int	
	channels 	map[string]chan string
	mtx 			sync.RXMutex
	handlers	[]Handler
}

func (c *Conveyer) RegisterDecorator(decorator Decorator, input string, output string) {
	inputChannel := c.getOrNew(input)
	outputChannel := c.getOrNew(output)

	c.addHandler(func(ctx Context) error {
		return decorator(ctx, inputChannel, outputChannel)
	})
}


func (c *Conveyer) RegisterMultiplexer(multiplexer Multiplexer, inputs []string, output string) {
	inputChannels := make([]chan string, 0, len(inputs))
	outputChannel := c.getOrNew(output)

	for _, nameInput := range inputs {
		inputChannels = append(inputChannels, c.getOrNew(nameInput))
	}

	c.addHandler(func (ctx context.Context) error {
		return multiplexer(ctx, inputChannels, outputChannel)
	})
}

func (c *Conveyer) RegisterSeparator(seporator Seporator, input string, output []string) {
	inputChannel := c.getOrNew(input)
	outputChannels := make([]chan string, 0, len(outputs))

	for _, nameOutput := range outputs {
		outputChannels = append(outputChannels, c.getOrNew(nameOutput))
	}

	c.addHandler(func (ctx context.Context) error {
		return seporator(ctx, inputChannel, outputChannels)
	})
}

func (c *Conveyer) getOrNew(name string) chan string {
	c.mtx.Lock()
	defer c.mtx.Unlock()

	if channel, ok := c.channels[name]; ok {
		return channel
	}

	channel := make(chan string, c.size)
	c.channels[name] = channel

	return channel
}

func (c *Conveyer) addHandler(handler Handler) {
	c.mtx.Lock()
	defer c.mtx.Unlock()

	c.handlers = append(c.handlers, handler)
}
