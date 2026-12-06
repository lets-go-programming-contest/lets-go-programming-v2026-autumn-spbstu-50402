package handlers

import (
	"context"
	"fmt"
	"strings"
	"sync"
)

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var readers sync.WaitGroup

	readInput := func(input chan string) {
		defer readers.Done()

		forward(ctx, input, output)
	}

	readers.Add(len(inputs))

	for _, input := range inputs {
		go readInput(input)
	}

	readers.Wait()

	if err := ctx.Err(); err != nil {
		return fmt.Errorf("multiplex: %w", err)
	}

	return nil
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
