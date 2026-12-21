package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

const (
	noDecorator   = "no decorator"
	decorated     = "decorated: "
	noMultiplexer = "no multiplexer"
)

var (
	errorCannotBeDecorated = errors.New("can't be decorated")
	errorNoChannels        = errors.New("channels not provided")
)

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	defer close(output)

	for {
		select {
		case <-ctx.Done():
			return nil
		case item, opened := <-input:
			if !opened {
				return nil
			}

			if !strings.Contains(item, noDecorator) {
				return errorCannotBeDecorated
			}

			if !strings.HasPrefix(item, decorated) {
				item = decorated + item
			}

			select {
			case <-ctx.Done():
			default:
				output <- item
			}
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	if len(inputs) == 0 {
		return errorNoChannels
	}

	defer close(output)

	var wg sync.WaitGroup
	for _, in := range inputs {
		wg.Add(1)
		go func(input chan string) {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case item, ok := <-input:
					if !ok {
						return
					}

					if strings.Contains(item, noMultiplexer) {
						continue
					}

					select {
					case <-ctx.Done():
						return
					case output <- item:
					}
				}
			}
		}(in)
	}

	wg.Wait()
	return nil
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return errorNoChannels
	}

	defer func() {
		for _, out := range outputs {
			close(out)
		}
	}()

	i := 0
	for {
		select {
		case <-ctx.Done():
			return nil
		case item, ok := <-input:
			if !ok {
				return nil
			}

			out := outputs[i%len(outputs)]
			i++
			select {
			case <-ctx.Done():
				return nil
			case out <- item:
			}
		}
	}
}
