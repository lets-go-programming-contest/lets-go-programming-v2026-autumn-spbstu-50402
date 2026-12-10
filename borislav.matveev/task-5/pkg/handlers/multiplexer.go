package handlers

import (
	"context"
	"strings"
	"sync"
)

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var workers sync.WaitGroup

	workers.Add(len(inputs))

	for _, input := range inputs {
		go func() {
			defer workers.Done()

			for {
				value, ok := receive(ctx, input)
				if !ok {
					return
				}

				if strings.Contains(value, "no multiplexer") {
					continue
				}

				if !send(ctx, output, value) {
					return
				}
			}
		}()
	}

	workers.Wait()

	return nil
}
