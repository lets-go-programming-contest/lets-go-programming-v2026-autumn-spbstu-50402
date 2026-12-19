package conveyer

import (
	"context"
	"sync"
)

func (f *Factory) Run(ctx context.Context) error {
	f.guard.Lock()

	if f.launched {
		f.guard.Unlock()

		return errAlreadyLaunched
	}

	f.launched = true
	workers := append([]func(context.Context) error(nil), f.workers...)
	f.guard.Unlock()

	innerCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	failures := make(chan error)

	var crew sync.WaitGroup

	crew.Add(len(workers))

	for index := range workers {
		worker := workers[index]

		go func() {
			defer crew.Done()

			if err := worker(innerCtx); err != nil {
				select {
				case failures <- err:
				case <-innerCtx.Done():
				}
			}
		}()
	}

	var outcome error

	select {
	case <-ctx.Done():
	case outcome = <-failures:
	}

	cancel()
	close(f.halt)
	crew.Wait()
	f.closeWires()

	return outcome
}

func (f *Factory) closeWires() {
	f.sendGuard.Lock()
	defer f.sendGuard.Unlock()

	f.guard.RLock()
	defer f.guard.RUnlock()

	for _, wire := range f.wires {
		close(wire)
	}
}
