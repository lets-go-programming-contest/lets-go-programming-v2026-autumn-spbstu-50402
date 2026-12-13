package conveyer

import "errors"

const undefined = "undefined"

var errChanNotFound = errors.New("chan not found")

func (c *Conveyer) Send(input string, data string) error {
	ch, ok := c.channels[input]
	if !ok {
		return errChanNotFound
	}

	c.sendMu.RLock()
	defer c.sendMu.RUnlock()

	select {
	case <-c.done:
		return errors.New("conveyer stopped")
	default:
	}

	select {
	case ch <- data:
		return nil
	case <-c.done:
		return errors.New("conveyer stopped")
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	ch, ok := c.channels[output]
	if !ok {
		return "", errChanNotFound
	}

	data, ok := <-ch
	if !ok {
		return undefined, nil
	}
	return data, nil
}
