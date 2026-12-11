package conveyer

import "context"

func (f *Factory) RegisterDecorator(
	fn func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	f.guard.Lock()
	defer f.guard.Unlock()

	in := f.wireLocked(input)
	out := f.wireLocked(output)

	f.workers = append(f.workers, func(ctx context.Context) error {
		return fn(ctx, in, out)
	})
}

func (f *Factory) RegisterMultiplexer(
	fn func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	f.guard.Lock()
	defer f.guard.Unlock()

	ins := f.wiresForLocked(inputs)
	out := f.wireLocked(output)

	f.workers = append(f.workers, func(ctx context.Context) error {
		return fn(ctx, ins, out)
	})
}

func (f *Factory) RegisterSeparator(
	fn func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	f.guard.Lock()
	defer f.guard.Unlock()

	in := f.wireLocked(input)
	outs := f.wiresForLocked(outputs)

	f.workers = append(f.workers, func(ctx context.Context) error {
		return fn(ctx, in, outs)
	})
}

func (f *Factory) wireLocked(name string) chan string {
	if ch, ok := f.wires[name]; ok {
		return ch
	}

	ch := make(chan string, f.capacity)
	f.wires[name] = ch

	return ch
}

func (f *Factory) wiresForLocked(names []string) []chan string {
	list := make([]chan string, len(names))
	for i, name := range names {
		list[i] = f.wireLocked(name)
	}

	return list
}
