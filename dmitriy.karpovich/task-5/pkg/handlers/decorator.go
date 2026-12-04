package handlers

import (
	"context"
	"errors"
	"strings"
)

const (
	undecorated   = "no decorator"
	decoratedPref = "decorated: "
)

var ErrUndecorated = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		value, ok := receive(ctx, input)
		if !ok {
			return nil
		}

		if strings.Contains(value, undecorated) {
			return ErrUndecorated
		}

		if !send(ctx, output, addPrefix(value)) {
			return nil
		}
	}
}

func addPrefix(value string) string {
	if strings.HasPrefix(value, decoratedPref) {
		return value
	}

	return decoratedPref + value
}
