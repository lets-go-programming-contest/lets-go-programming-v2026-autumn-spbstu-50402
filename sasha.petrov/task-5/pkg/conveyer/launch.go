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

	inner, stop := context.WithCancel(ctx)
	defer stop()

	failures := make(chan error, 1)

	var crew sync.WaitGroup

	crew.Add(len(workers))

	for index := range workers {
		worker := workers[index]

		go func() {
			defer crew.Done()

			if err := worker(inner); err != nil {
				select {
				case failures <- err:
				default:
				}
			}
		}()
	}

	var outcome error

	select {
	case <-ctx.Done():
	case outcome = <-failures:
	}

	stop()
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
