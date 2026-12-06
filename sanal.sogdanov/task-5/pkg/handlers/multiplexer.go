package handlers

import (
	"context"
	"strings"
	"sync"
)

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var readers sync.WaitGroup
	for _, input := range inputs {
		readers.Add(1)
		go func(input chan string) {
			defer readers.Done()
			forward(ctx, input, output)
		}(input)
	}
	readers.Wait()
	return ctx.Err()
}

func forward(ctx context.Context, input <-chan string, output chan<- string) {
	for {
		select {
		case <-ctx.Done():
			return
		case value, ok := <-input:
			if !ok {
				return
			}
			if strings.Contains(value, "no multiplexer") {
				continue
			}
			select {
			case <-ctx.Done():
				return
			case output <- value:
			}
		}
	}
}
