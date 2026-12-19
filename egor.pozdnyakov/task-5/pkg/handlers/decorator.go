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
		data, ok := receive(ctx, input)
		if !ok {
			return nil
		}

		if strings.Contains(data, noDecoratorMarker) {
			return fmt.Errorf("%w: %s", ErrCantBeDecorated, data)
		}

		if !strings.HasPrefix(data, decoratorPrefix) {
			data = decoratorPrefix + data
		}

		if !send(ctx, output, data) {
			return nil
		}
	}
}
