//логика обработчиков

package conveyer

import "context"

type Decorator struct {
	input  chan string
	output chan string
	fn     func(context.Context, chan string, chan string) error
}

func (d *Decorator) Process(ctx context.Context) error {
	return d.fn(ctx, d.input, d.output)
}

type Multiplexer struct {
	inputs []chan string
	output chan string
	fn     func(context.Context, []chan string, chan string) error
}

func (m *Multiplexer) Process(ctx context.Context) error {
	return m.fn(ctx, m.inputs, m.output)
}

type Separator struct {
	input   chan string
	outputs []chan string
	fn      func(context.Context, chan string, []chan string) error
}

func (s *Separator) Process(ctx context.Context) error {
	return s.fn(ctx, s.input, s.outputs)
}
