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

	for i := range workers {
		worker := workers[i]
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

	crew.Wait()

	return outcome
}
