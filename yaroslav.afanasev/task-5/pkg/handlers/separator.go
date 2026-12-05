package handlers

import "context"

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return nil
	}
	index := 0
	for {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}
			output := outputs[index%len(outputs)]
			index++
			select {
			case output <- data:
			case <-ctx.Done():
				return nil
			}
		}
	}
}
