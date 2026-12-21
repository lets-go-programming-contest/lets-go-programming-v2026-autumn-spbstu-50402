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
	errCannotBeDecorated = errors.New("can't be decorated")
	errNoChannels        = errors.New("channels not provided")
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

			if strings.Contains(item, noDecorator) {
				return errCannotBeDecorated
			}

			if !strings.HasPrefix(item, decorated) {
				item = decorated + item
			}

			select {
			case <-ctx.Done():
				return nil
			case output <- item:
			}
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	if len(inputs) == 0 {
		return errNoChannels
	}

	defer close(output)

	var waitGroup sync.WaitGroup

	for _, inputChannel := range inputs {
		waitGroup.Add(1)

		go func(channel chan string) {
			defer waitGroup.Done()

			for {
				select {
				case <-ctx.Done():
					return
				case item, ok := <-channel:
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
		}(inputChannel)
	}

	waitGroup.Wait()

	return nil
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return errNoChannels
	}

	defer func() {
		for _, out := range outputs {
			close(out)
		}
	}()

	index := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case item, ok := <-input:
			if !ok {
				return nil
			}

			out := outputs[index%len(outputs)]
			index++

			select {
			case <-ctx.Done():
				return nil
			case out <- item:
			}
		}
	}
}
