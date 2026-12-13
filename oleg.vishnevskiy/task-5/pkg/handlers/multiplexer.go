package handlers

import (
	"context"
	"strings"
	"sync"
)

const multiplexerBufferMultiplier = 10

func multiplexerWorker(ctx context.Context, ch chan string, merged chan string, wg *sync.WaitGroup) {
	for {
		select {
		case <-ctx.Done():
			wg.Done()
			return
		case v, ok := <-ch:
			if !ok {
				wg.Done()
				return
			}
			select {
			case <-ctx.Done():
				wg.Done()
				return
			case merged <- v:
			}
		}
	}
}

func closeMerged(wg *sync.WaitGroup, merged chan string) {
	wg.Wait()
	close(merged)
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	merged := make(chan string, len(inputs)*multiplexerBufferMultiplier)

	var wg sync.WaitGroup
	for _, in := range inputs {
		wg.Add(1)
		go multiplexerWorker(ctx, in, merged, &wg)
	}

	go closeMerged(&wg, merged)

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
