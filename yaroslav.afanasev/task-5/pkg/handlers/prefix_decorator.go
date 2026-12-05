package handlers

import (
	"context"
	"fmt"
	"strings"
)

const decoratedPrefix = "decorated: "

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}
			if strings.Contains(data, "no decorator") {
				return fmt.Errorf("string can't be decorated: %q", data)
			}
			result := data
			if !strings.HasPrefix(data, decoratedPrefix) {
				result = decoratedPrefix + data
			}
			select {
			case output <- result:
			case <-ctx.Done():
				return nil
			}
		}
	}
}
