package conveyer

import (
	"context"
	"errors"
	"sync"
)

var errAlreadyStarted = errors.New("conveyer already started")

func (c *Conveyer) Run(ctx context.Context) error {
	c.registryMu.Lock()

	if c.started {
		c.registryMu.Unlock()

		return errAlreadyStarted
	}

	c.started = true
	c.registryMu.Unlock()

	ctx, cancel := context.WithCancel(ctx)
	errCh := make(chan error, len(c.handlers))

	var waitGroup sync.WaitGroup

	for _, handler := range c.handlers {
		waitGroup.Add(1)

		go func(handlerFunc func(context.Context) error) {
			defer waitGroup.Done()

			if err := handlerFunc(ctx); err != nil {
				errCh <- err
			}
		}(handler)
	}

	var err error
	select {
	case <-ctx.Done():
	case err = <-errCh:
	}

	cancel()
	close(c.done)
	waitGroup.Wait()
	close(errCh)

	c.sendMu.Lock()
	defer c.sendMu.Unlock()

	for _, channel := range c.channels {
		close(channel)
	}

	return err
}
