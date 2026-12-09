package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

const (
	decoratedPrefix     = "decorated: "
	noDecoratorMarker   = "no decorator"
	noMultiplexerMarker = "no multiplexer"
)

var ErrCantBeDecorated = errors.New("can't be decorated")

func PrefixDecoratorFunc(
	ctx context.Context,
	input chan string,
	output chan string,
) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}

		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			decorated, err := decorate(data)
			if err != nil {
				return err
			}

			select {
			case <-ctx.Done():
				return nil
			case output <- decorated:
			}
		}
	}
}

func SeparatorFunc(
	ctx context.Context,
	input chan string,
	outputs []chan string,
) error {
	index := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}

		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			if len(outputs) == 0 {
				continue
			}

			select {
			case <-ctx.Done():
				return nil
			case outputs[index] <- data:
				index = (index + 1) % len(outputs)
			}
		}
	}
}

func MultiplexerFunc(
	ctx context.Context,
	inputs []chan string,
	output chan string,
) error {
	var waitGroup sync.WaitGroup

	for _, input := range inputs {
		waitGroup.Add(1)

		go func(channel chan string) {
			defer waitGroup.Done()

			forwardInput(ctx, channel, output)
		}(input)
	}

	waitGroup.Wait()

	return nil
}

func decorate(data string) (string, error) {
	if strings.Contains(data, noDecoratorMarker) {
		return "", ErrCantBeDecorated
	}

	if !strings.HasPrefix(data, decoratedPrefix) {
		return decoratedPrefix + data, nil
	}

	return data, nil
}

func forwardInput(
	ctx context.Context,
	input chan string,
	output chan string,
) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		select {
		case <-ctx.Done():
			return
		case data, ok := <-input:
			if !ok {
				return
			}

			if strings.Contains(data, noMultiplexerMarker) {
				continue
			}

			select {
			case <-ctx.Done():
				return
			case output <- data:
			}
		}
	}
}
