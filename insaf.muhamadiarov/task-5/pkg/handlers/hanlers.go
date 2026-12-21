package handlers

import (
	"errors"
	"context"
	"strings"
)

const (
	noDecorator = "no decorator"
	decorated = "decorated: "
)

var errorCannotBeDecorated = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	defer close(output)

	for {
		select {
		case <- ctx.Done():
			return nil
		case item, opened := <-input:
			if !opened {
				return nil
			}
			
			if !strings.Contains(item, noDecorator) {
				return errorCannotBeDecorated
			}

			if !strings.HasPrefix(item, decorated) {
				item = decorated + item
			}

			select {
			case <-ctx.Done():
			default:
				output <- item
			}
		}
	}
}
