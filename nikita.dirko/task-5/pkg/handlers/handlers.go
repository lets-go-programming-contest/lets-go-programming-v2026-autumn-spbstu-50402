package handlers

import (
	"context"
	"errors"
	"reflect"
	"strings"
)

var errCannotBeDecorated = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(data, "no decorator") {
				return errCannotBeDecorated
			}

			if !strings.HasPrefix(data, "decorated: ") {
				data = "decorated: " + data
			}

			select {
			case output <- data:
			case <-ctx.Done():
				return nil
			}
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	next := 0

	for {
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

			output := outputs[next]
			next = (next + 1) % len(outputs)

			select {
			case output <- data:
			case <-ctx.Done():
				return nil
			}
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	cases := make([]reflect.SelectCase, 0, len(inputs)+1)
	cases = append(cases, reflect.SelectCase{
		Dir:  reflect.SelectRecv,
		Chan: reflect.ValueOf(ctx.Done()),
		Send: reflect.Value{},
	})

	for _, input := range inputs {
		cases = append(cases, reflect.SelectCase{
			Dir:  reflect.SelectRecv,
			Chan: reflect.ValueOf(input),
			Send: reflect.Value{},
		})
	}

	for len(cases) > 1 {
		chosen, value, ok := reflect.Select(cases)
		if chosen == 0 {
			return nil
		}

		if !ok {
			cases = append(cases[:chosen], cases[chosen+1:]...)

			continue
		}

		if strings.Contains(value.String(), "no multiplexer") {
			continue
		}

		select {
		case output <- value.String():
		case <-ctx.Done():
			return nil
		}
	}

	return nil
}
