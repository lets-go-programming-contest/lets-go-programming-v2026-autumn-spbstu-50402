package handlers

import (
	"context"
	"fmt"
	"strings"
)

const decoratedPrefix = "decorated: "

type decorationError struct {
	data string
}

func (e *decorationError) Error() string {
	return fmt.Sprintf("string can't be decorated: %q", e.data)
}

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		data, opened := receive(ctx, input)
		if !opened {
			return nil
		}

		if strings.Contains(data, "no decorator") {
			return &decorationError{data: data}
		}

		if !trySend(ctx, output, decoratePrefix(data)) {
			return nil
		}
	}
}

func decoratePrefix(data string) string {
	if strings.HasPrefix(data, decoratedPrefix) {
		return data
	}

	return decoratedPrefix + data
}
