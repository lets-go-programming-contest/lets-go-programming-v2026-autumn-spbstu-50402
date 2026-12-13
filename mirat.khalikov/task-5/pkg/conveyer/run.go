package conveyer

import (
	"context"
	"sync"
)

func (c *Conveyer) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	errCh := make(chan error, len(c.handlers))
	var wg sync.WaitGroup

	for _, handler := range c.handlers {
		wg.Add(1)
		go func(fn func(context.Context) error) {
			defer wg.Done()
			if err := fn(ctx); err != nil {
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
	wg.Wait()

	c.sendMu.Lock()
	defer c.sendMu.Unlock()
	for _, ch := range c.channels {
		close(ch)
	}
	return err
}
