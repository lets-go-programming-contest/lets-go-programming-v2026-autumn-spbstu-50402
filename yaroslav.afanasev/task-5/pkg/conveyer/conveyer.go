package conveyer

import (
	"context"
)

type decoratorFunc func(ctx context.Context, input chan string, output chan string) error
type multiplexerFunc func(ctx context.Context, inputs []chan string, output chan string) error
type separatorFunc func(ctx context.Context, input chan string, outputs []chan string) error

type decorator struct {
	fn     decoratorFunc
	input  string
	output string
}

type multiplexer struct {
	fn     multiplexerFunc
	inputs []string
	output string
}

type separator struct {
	fn      separatorFunc
	input   string
	outputs []string
}
