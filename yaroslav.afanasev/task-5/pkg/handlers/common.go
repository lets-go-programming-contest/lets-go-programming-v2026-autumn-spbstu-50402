package handlers

import "context"

func receive(ctx context.Context, input chan string) (string, bool) {
	select {
	case <-ctx.Done():
		return "", false
	case data, opened := <-input:
		return data, opened
	}
}

func trySend(ctx context.Context, output chan string, data string) bool {
	select {
	case output <- data:
		return true
	case <-ctx.Done():
		return false
	}
}
