package handlers

import (
	"context"
	"errors"
	"strings"
)

const (
	decorText     = "decorated: "
	decorStopMark = "no decorator"
)

var (
	errCannotDecorate = errors.New("can’t be decorated")
	errNoOutputs      = errors.New("separator has no outputs")
)

func PrefixDecoratorFunc(
	ctx context.Context,
	input chan string,
	output chan string,
) error {
	for {
		select {
		case <-ctx.Done():
			return nil

		case data, open := <-input:
			if !open {
				return nil
			}

			if strings.Contains(data, decorStopMark) {
				return errCannotDecorate
			}

			if !strings.HasPrefix(data, decorText) {
				data = decorText + data
			}

			select {
			case output <- data:
			case <-ctx.Done():
				return nil
			}
		}
	}
}

func SeparatorFunc(
	ctx context.Context,
	input chan string,
	outputs []chan string,
) error {
	if len(outputs) == 0 {
		return errNoOutputs
	}

	turn := 0

	for {
		select {
		case <-ctx.Done():
			return nil

		case data, open := <-input:
			if !open {
				return nil
			}

			vessel := outputs[turn]
			turn = (turn + 1) % len(outputs)

			select {
			case vessel <- data:
			case <-ctx.Done():
				return nil
			}
		}
	}
}
