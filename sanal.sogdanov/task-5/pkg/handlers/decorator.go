package handlers

import (
	"context"
	"errors"
	"strings"
)

const decoratedPrefix = "decorated: "

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case value, ok := <-input:
			if !ok {
				return nil
			}
			if strings.Contains(value, "no decorator") {
				return errors.New("cannot be decorated")
			}
			if !strings.HasPrefix(value, decoratedPrefix) {
				value = decoratedPrefix + value
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case output <- value:
			}
		}
	}
}
