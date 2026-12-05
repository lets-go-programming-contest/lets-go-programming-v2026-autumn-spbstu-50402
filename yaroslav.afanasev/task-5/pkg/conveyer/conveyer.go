package conveyer

import (
	"context"
	"sync"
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

type Conveyer struct {
	size int

	mu           sync.RWMutex
	chans        map[string]chan string
	decorators   []decorator
	multiplexers []multiplexer
	separators   []separator

	ctx context.Context
}

func New(size int) *Conveyer {
	if size < 0 {
		size = 0
	}
	return &Conveyer{
		size:  size,
		chans: make(map[string]chan string),
		ctx:   context.Background(),
	}
}
