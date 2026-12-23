package handlers

import (
	"context"
	"strings"
	"sync"
)

const noMultiplexerMarker = "no multiplexer"

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var waitGroup sync.WaitGroup

	for _, input := range inputs {
		waitGroup.Add(1)

		go func() {
			defer waitGroup.Done()

			forward(ctx, input, output)
		}()
	}

	waitGroup.Wait()

	return nil
}

func forward(ctx context.Context, input chan string, output chan string) {
	for {
		data, err := receive(ctx, input)
		if err != nil {
			return
		}

		if strings.Contains(data, noMultiplexerMarker) {
			continue
		}

		if err := send(ctx, output, data); err != nil {
			return
		}
	}
}
