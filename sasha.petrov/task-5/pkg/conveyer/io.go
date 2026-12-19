package conveyer

const undefinedValue = "undefined"

func (f *Factory) Send(input string, data string) error {
	wire, found := f.findWire(input)
	if !found {
		return errMissingWire
	}

	f.sendGuard.RLock()
	defer f.sendGuard.RUnlock()

	select {
	case <-f.halt:
		return errHalted
	default:
	}

	select {
	case wire <- data:
		return nil
	case <-f.halt:
		return errHalted
	}
}

func (f *Factory) Recv(output string) (string, error) {
	wire, found := f.findWire(output)
	if !found {
		return "", errMissingWire
	}

	value, open := <-wire
	if !open {
		return undefinedValue, nil
	}

	return value, nil
}

func (f *Factory) findWire(name string) (chan string, bool) {
	f.guard.RLock()
	defer f.guard.RUnlock()

	wire, found := f.wires[name]

	return wire, found
}
