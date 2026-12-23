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
		data, err := receive(ctx, input)
		if err != nil {
			return ignoreCompletion(err)
		}

		if err := send(ctx, outputs[index], data); err != nil {
			return ignoreCompletion(err)
		}

		index = (index + 1) % len(outputs)
	}
}
