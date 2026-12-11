package handlers

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/sync/errgroup"
)

const (
	decorText     = "decorated: "
	decorStopMark = "no decorator"
	multiStopMark = "no multiplexer"
)

var (
	errCannotDecorate = errors.New("can't be decorated")
	errNoOutputs      = errors.New("separator has no outputs")
	errNoInputs       = errors.New("multiplexer has no inputs")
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

func MultiplexerFunc(
	ctx context.Context,
	inputs []chan string,
	output chan string,
) error {
	if len(inputs) == 0 {
		return errNoInputs
	}

	group, groupCtx := errgroup.WithContext(ctx)

	for _, inputWire := range inputs {
		group.Go(func() error {
			for {
				select {
				case <-groupCtx.Done():
					return nil

				case data, open := <-inputWire:
					if !open {
						return nil
					}

					if strings.Contains(data, multiStopMark) {
						continue
					}

					select {
					case output <- data:
					case <-groupCtx.Done():
						return nil
					}
				}
			}
		})
	}

	if err := group.Wait(); err != nil {
		return fmt.Errorf("multiplexer: %w", err)
	}

	return nil
}
