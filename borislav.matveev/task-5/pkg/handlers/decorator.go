package handlers

import (
	"context"
	"errors"
	"strings"
)

var errCannotDecorate = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input, output chan string) error {
	const prefix = "decorated: "

	for {
		value, ok := receive(ctx, input)
		if !ok {
			return nil
		}

		if strings.Contains(value, "no decorator") {
			return errCannotDecorate
		}

		if !strings.HasPrefix(value, prefix) {
			value = prefix + value
		}

		if !send(ctx, output, value) {
			return nil
		}
	}
}
