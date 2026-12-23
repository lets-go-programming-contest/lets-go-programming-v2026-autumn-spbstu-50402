// логика обработчиков
package conveyer

import "context"

type Decorator struct {
	input  chan string
	output chan string
	fn     func(context.Context, chan string, chan string) error
}

func newDecorator(
	handlerFunc func(context.Context, chan string, chan string) error,
	input chan string,
	output chan string,
) *Decorator {
	return &Decorator{
		input:  input,
		output: output,
		fn:     handlerFunc,
	}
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

func newMultiplexer(
	handlerFunc func(context.Context, []chan string, chan string) error,
	inputs []chan string,
	output chan string,
) *Multiplexer {
	return &Multiplexer{
		inputs: inputs,
		output: output,
		fn:     handlerFunc,
	}
}

type Separator struct {
	input   chan string
	outputs []chan string
	fn      func(context.Context, chan string, []chan string) error
}

func (s *Separator) Process(ctx context.Context) error {
	return s.fn(ctx, s.input, s.outputs)
}

func newSeparator(
	handlerFunc func(context.Context, chan string, []chan string) error,
	input chan string,
	outputs []chan string,
) *Separator {
	return &Separator{
		input:   input,
		outputs: outputs,
		fn:      handlerFunc,
	}
}
