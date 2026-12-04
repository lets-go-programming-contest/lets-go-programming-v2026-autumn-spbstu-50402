package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

var ErrNoChannels = errors.New("chans not passed")

const unmultiplexed = "no multiplexer"

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	if len(inputs) == 0 {
		return ErrNoChannels
	}

	var waitGroup sync.WaitGroup

	for _, input := range inputs {
		waitGroup.Add(1)

		forward := func() {
			forwardInput(ctx, input, output, &waitGroup)
		}
		go forward()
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
		value, ok := receive(ctx, input)
		if !ok {
			return
		}

		if strings.Contains(value, unmultiplexed) {
			continue
		}

		if !send(ctx, output, value) {
			return
		}
	}
}
