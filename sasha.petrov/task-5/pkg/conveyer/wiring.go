package conveyer

import "context"

func (f *Factory) RegisterDecorator(
	decorFunc func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	f.guard.Lock()
	defer f.guard.Unlock()

	inputWire := f.wireLocked(input)
	outputWire := f.wireLocked(output)

	f.workers = append(f.workers, func(ctx context.Context) error {
		return decorFunc(ctx, inputWire, outputWire)
	})
}

func (f *Factory) RegisterMultiplexer(
	multiFunc func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	f.guard.Lock()
	defer f.guard.Unlock()

	inputWires := f.wiresForLocked(inputs)
	outputWire := f.wireLocked(output)

	f.workers = append(f.workers, func(ctx context.Context) error {
		return multiFunc(ctx, inputWires, outputWire)
	})
}

func (f *Factory) RegisterSeparator(
	separateFunc func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	f.guard.Lock()
	defer f.guard.Unlock()

	inputWire := f.wireLocked(input)
	outputWires := f.wiresForLocked(outputs)

	f.workers = append(f.workers, func(ctx context.Context) error {
		return separateFunc(ctx, inputWire, outputWires)
	})
}

func (f *Factory) wireLocked(name string) chan string {
	if wire, ok := f.wires[name]; ok {
		return wire
	}

	wire := make(chan string, f.capacity)
	f.wires[name] = wire

	return wire
}

func (f *Factory) wiresForLocked(names []string) []chan string {
	wires := make([]chan string, len(names))

	for index, name := range names {
		wires[index] = f.wireLocked(name)
	}

	return wires
}
