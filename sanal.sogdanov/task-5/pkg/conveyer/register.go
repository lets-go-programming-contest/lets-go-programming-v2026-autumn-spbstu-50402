package conveyer

import "context"

func (c *Conveyer) RegisterDecorator(
	handler func(context.Context, chan string, chan string) error,
	input string,
	output string,
) {
	c.register(func() func(context.Context) error {
		in := c.channel(input)
		out := c.channel(output)

		return func(ctx context.Context) error {
			return handler(ctx, in, out)
		}
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	c.register(func() func(context.Context) error {
		in := c.channelList(inputs)
		out := c.channel(output)

		return func(ctx context.Context) error {
			return handler(ctx, in, out)
		}
	})
}

func (c *Conveyer) RegisterSeparator(
	handler func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	c.register(func() func(context.Context) error {
		in := c.channel(input)
		out := c.channelList(outputs)

		return func(ctx context.Context) error {
			return handler(ctx, in, out)
		}
	})
}

func (c *Conveyer) register(bind func() func(context.Context) error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		panic("conveyer: register handlers before Run")
	}

	boundHandler := bind()
	c.handlers = append(c.handlers, boundHandler)
}

func (c *Conveyer) channel(name string) chan string {
	Channel, exists := c.channels[name]
	if !exists {
		Channel = make(chan string, c.size)
		c.channels[name] = Channel
	}

	return Channel
}

func (c *Conveyer) channelList(names []string) []chan string {
	channels := make([]chan string, len(names))
	for i, name := range names {
		channels[i] = c.channel(name)
	}

	return channels
}
