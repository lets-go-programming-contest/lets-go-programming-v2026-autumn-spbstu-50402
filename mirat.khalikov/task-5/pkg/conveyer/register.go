package conveyer

import "context"

func (c *Conveyer) getOrCreateChannel(name string) chan string {
	channel, ok := c.channels[name]
	if !ok {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *Conveyer) getOrCreateChannels(names []string) []chan string {
	channels := make([]chan string, len(names))
	for i, name := range names {
		channels[i] = c.getOrCreateChannel(name)
	}

	return channels
}

func (c *Conveyer) RegisterDecorator(
	handlerFunc func(context.Context, chan string, chan string) error,
	input string,
	output string,
) {
	c.registryMu.Lock()
	defer c.registryMu.Unlock()

	if c.started {
		return
	}

	in := c.getOrCreateChannel(input)
	out := c.getOrCreateChannel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFunc(ctx, in, out)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handlerFunc func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	c.registryMu.Lock()
	defer c.registryMu.Unlock()

	if c.started {
		return
	}

	in := c.getOrCreateChannels(inputs)
	out := c.getOrCreateChannel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFunc(ctx, in, out)
	})
}

func (c *Conveyer) RegisterSeparator(
	handlerFunc func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	c.registryMu.Lock()
	defer c.registryMu.Unlock()

	if c.started {
		return
	}

	in := c.getOrCreateChannel(input)
	out := c.getOrCreateChannels(outputs)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFunc(ctx, in, out)
	})
}
