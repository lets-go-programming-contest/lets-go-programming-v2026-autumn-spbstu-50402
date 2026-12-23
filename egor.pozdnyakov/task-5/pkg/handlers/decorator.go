package handlers

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

const (
	decoratorPrefix   = "decorated: "
	noDecoratorMarker = "no decorator"
)

var ErrCantBeDecorated = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		data, err := receive(ctx, input)
		if err != nil {
			return ignoreCompletion(err)
		}

		if strings.Contains(data, noDecoratorMarker) {
			return fmt.Errorf("%w: %s", ErrCantBeDecorated, data)
		}

		if !strings.HasPrefix(data, decoratorPrefix) {
			data = decoratorPrefix + data
		}

		if err := send(ctx, output, data); err != nil {
			return ignoreCompletion(err)
		}
	}
}
