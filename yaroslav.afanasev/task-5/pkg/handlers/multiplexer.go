package handlers

import (
	"context"
	"strings"
	"sync"
)

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	if len(inputs) == 0 {
		return nil
	}

	waitGroup := sync.WaitGroup{}
	waitGroup.Add(len(inputs))

	for _, input := range inputs {
		go forwardInput(ctx, input, output, &waitGroup)
	}

	waitGroup.Wait()

	return nil
}

func forwardInput(
	ctx context.Context,
	input chan string,
	output chan string,
	waitGroup *sync.WaitGroup,
) {
	defer waitGroup.Done()

	for {
		data, opened := receive(ctx, input)
		if !opened {
			return
		}

		if strings.Contains(data, "no multiplexer") {
			continue
		}

		if !trySend(ctx, output, data) {
			return
		}
	}
}
