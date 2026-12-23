package handlers

import (
	"context"
	"errors"
)

var (
	errStopped     = errors.New("handler is stopped")
	errInputClosed = errors.New("input channel is closed")
)

func receive(ctx context.Context, input chan string) (string, error) {
	select {
	case <-ctx.Done():
		return "", errStopped
	case data, ok := <-input:
		if !ok {
			return "", errInputClosed
		}

		return data, nil
	}
}

func send(ctx context.Context, output chan string, data string) error {
	select {
	case <-ctx.Done():
		return errStopped
	case output <- data:
		return nil
	}
}

func ignoreCompletion(err error) error {
	if errors.Is(err, errStopped) || errors.Is(err, errInputClosed) {
		return nil
	}

	return err
}
