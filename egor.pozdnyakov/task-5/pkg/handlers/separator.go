package handlers

import (
	"context"
	"errors"
)

var ErrNoOutputs = errors.New("separator has no outputs")

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return ErrNoOutputs
	}

	index := 0

	for {
		data, ok := receive(ctx, input)
		if !ok {
			return nil
		}

		if !send(ctx, outputs[index], data) {
			return nil
		}

		index = (index + 1) % len(outputs)
	}
}
