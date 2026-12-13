package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

type Conveyer interface {
	RegisterDecorator(
		fn func(ctx context.Context, input chan string, output chan string) error,
		input string,
		output string,
	)
	RegisterMultiplexer(
		fn func(ctx context.Context, inputs []chan string, output chan string) error,
		inputs []string,
		output string,
	)
	RegisterSeparator(
		fn func(ctx context.Context, input chan string, outputs []chan string) error,
		input string,
		outputs []string,
	)
	Run(ctx context.Context) error
	Send(input string, data string) error
	Recv(output string) (string, error)
}

type decorator struct {
	fn     func(context.Context, chan string, chan string) error
	input  string
	output string
}

type multiplexer struct {
	fn     func(context.Context, []chan string, chan string) error
	inputs []string
	output string
}

type separator struct {
	fn      func(context.Context, chan string, []chan string) error
	input   string
	outputs []string
}

type conveyer struct {
	mu sync.RWMutex

	chans   map[string]chan string
	outputs map[string]chan string

	decorators   []decorator
	multiplexers []multiplexer
	separators   []separator

	done    chan struct{}
	errChan chan error
	wg      sync.WaitGroup
}
