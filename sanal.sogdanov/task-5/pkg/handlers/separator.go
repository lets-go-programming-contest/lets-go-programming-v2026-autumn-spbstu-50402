package handlers

import (
	"context"
	"errors"
)

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return errors.New("separator needs at least one output")
	}

	next := 0
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case value, ok := <-input:
			if !ok {
				return nil
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case outputs[next] <- value:
				next = (next + 1) % len(outputs)
			}
		}
	}
}
