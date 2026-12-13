package handlers

import (
	"context"
	"strings"
	"sync"
)

const multiplexerBufferMultiplier = 10

func multiplexerWorker(
	ctx context.Context,
	inputChan chan string,
	mergedChan chan string,
	waitGroup *sync.WaitGroup,
) {
	for {
		select {
		case <-ctx.Done():
			waitGroup.Done()

			return
		case value, ok := <-inputChan:
			if !ok {
				waitGroup.Done()

				return
			}

			select {
			case <-ctx.Done():
				waitGroup.Done()

				return
			case mergedChan <- value:
			}
		}
	}
}

func closeMerged(waitGroup *sync.WaitGroup, mergedChan chan string) {
	waitGroup.Wait()

	close(mergedChan)
}

func MultiplexerFunc(
	ctx context.Context,
	inputs []chan string,
	output chan string,
) error {
	merged := make(chan string, len(inputs)*multiplexerBufferMultiplier)

	var waitGroup sync.WaitGroup

	for _, inputChan := range inputs {
		waitGroup.Add(1)

		go multiplexerWorker(ctx, inputChan, merged, &waitGroup)
	}

	go closeMerged(&waitGroup, merged)

	for {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-merged:
			if !ok {
				return nil
			}

			if strings.Contains(data, "no multiplexer") {
				continue
			}

			select {
			case <-ctx.Done():
				return nil
			case output <- data:
			}
		}
	}
}
