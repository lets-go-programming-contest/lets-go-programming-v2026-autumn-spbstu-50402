package handlers

import "context"

func receive(ctx context.Context, input chan string) (string, bool) {
	select {
	case <-ctx.Done():
		return "", false
	case data, ok := <-input:
		return data, ok
	}
}

func send(ctx context.Context, output chan string, data string) bool {
	select {
	case <-ctx.Done():
		return false
	case output <- data:
		return true
	}
}
