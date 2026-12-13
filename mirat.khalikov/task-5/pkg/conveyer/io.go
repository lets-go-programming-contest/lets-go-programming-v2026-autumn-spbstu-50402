package conveyer

import "errors"

const undefined = "undefined"

var (
	errChanNotFound    = errors.New("chan not found")
	errConveyerStopped = errors.New("conveyer stopped")
)

func (c *Conveyer) Send(input string, data string) error {
	channel, found := c.channels[input]
	if !found {
		return errChanNotFound
	}

	c.sendMu.RLock()
	defer c.sendMu.RUnlock()

	select {
	case <-c.done:
		return errConveyerStopped
	default:
	}

	select {
	case channel <- data:
		return nil
	case <-c.done:
		return errConveyerStopped
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	channel, found := c.channels[output]
	if !found {
		return "", errChanNotFound
	}

	data, open := <-channel
	if !open {
		return undefined, nil
	}

	return data, nil
}
