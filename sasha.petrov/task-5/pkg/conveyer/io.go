package conveyer

func (f *Factory) Send(input string, data string) error {
	ch, ok := f.findWire(input)
	if !ok {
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
	case ch <- data:
		return nil
	case <-f.halt:
		return errHalted
	}
}

func (f *Factory) findWire(name string) (chan string, bool) {
	f.guard.RLock()
	defer f.guard.RUnlock()

	ch, ok := f.wires[name]

	return ch, ok
}

func (f *Factory) Recv(output string) (string, error) {
	ch, ok := f.findWire(output)
	if !ok {
		return "", errMissingWire
	}

	value, open := <-ch
	if !open {
		return "undefined", nil
	}

	return value, nil
}
