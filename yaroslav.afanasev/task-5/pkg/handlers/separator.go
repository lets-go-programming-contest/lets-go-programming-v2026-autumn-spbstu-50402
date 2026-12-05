package handlers

import "context"

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return nil
	}

	index := 0

	for {
		data, opened := receive(ctx, input)
		if !opened {
			return nil
		}

		output := outputs[index%len(outputs)]
		index++

		if !trySend(ctx, output, data) {
			return nil
		}
	}
}
