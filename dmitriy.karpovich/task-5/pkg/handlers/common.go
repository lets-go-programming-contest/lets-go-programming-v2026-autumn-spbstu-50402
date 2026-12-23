package handlers

import "context"

func receive(ctx context.Context, input <-chan string) (string, bool) {
	select {
	case <-ctx.Done():
		return "", false
	case value, ok := <-input:
		return value, ok
	}
}

func send(ctx context.Context, output chan<- string, value string) bool {
	select {
	case <-ctx.Done():
		return false
	case output <- value:
		return true
	}
}
