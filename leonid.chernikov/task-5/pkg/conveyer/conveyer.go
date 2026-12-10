//основные структуры и методы конвейера

package conveyer

import "context"

type Handler interface {
	Process(ctx context.Context) error
}

type Conveyer struct {
	size     int
	channels map[string]chan string
	handlers []Handler
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
		handlers: make([]Handler, 0),
	}
}

func (c *Conveyer) getOrCreateChannel(name string) chan string {
	return nil // TODO
}

// ---
func (c *Conveyer) RegisterDecorator(
	fn func(context.Context, chan string, chan string) error,
	input string,
	output string,
) {
	// TODO
}

func (c *Conveyer) RegisterMultiplexer(
	fn func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	// TODO
}

func (c *Conveyer) RegisterSeparator(
	fn func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	// TODO
}

//---

func (c *Conveyer) Run(ctx context.Context) error {
	return nil // TODO
}

func (c *Conveyer) Send(input string, data string) error {
	return nil // TODO
}

func (c *Conveyer) Recv(output string) (string, error) {
	return "", nil // TODO
}
