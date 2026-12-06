package handlers

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

const decoratedPrefix = "decorated: "

var errCannotBeDecorated = errors.New("cannot be decorated")

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("decorate: %w", ctx.Err())
		case value, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(value, "no decorator") {
				return errCannotBeDecorated
			}

			if !strings.HasPrefix(value, decoratedPrefix) {
				value = decoratedPrefix + value
			}

			select {
			case <-ctx.Done():
				return fmt.Errorf("decorate: %w", ctx.Err())
			case output <- value:
			}
		}
	}
}
