package handlers

import (
	"context"
	"errors"
)

var errNoOutputs = errors.New("separator needs an output")

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return errNoOutputs
	}

	index := 0

	for {
		value, ok := receive(ctx, input)
		if !ok {
			return nil
		}

		if !send(ctx, outputs[index], value) {
			return nil
		}

		index = (index + 1) % len(outputs)
	}
}
