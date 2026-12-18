package handlers

import (
	"context"
	"errors"
)

var errNoSeparatorOutputs = errors.New("separator needs at least one output")

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return errNoSeparatorOutputs
	}

	next := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case value, ok := <-input:
			if !ok {
				return nil
			}

			select {
			case <-ctx.Done():
				return nil
			case outputs[next] <- value:
				next = (next + 1) % len(outputs)
			}
		}
	}
}
