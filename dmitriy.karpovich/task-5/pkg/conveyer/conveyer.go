package conveyer

import (
	"context"
	"sync"
)

type handlerFunc func(context.Context) error

type Conveyer struct {
	size     int
	mu       sync.RWMutex
	sendMu   sync.RWMutex
	channels map[string]chan string
	handlers []handlerFunc
	started  bool
	stop     chan struct{}
}

func New(size int) *Conveyer {
	if size < 0 {
		size = 0
	}

	return &Conveyer{
		size:     size,
		mu:       sync.RWMutex{},
		sendMu:   sync.RWMutex{},
		channels: make(map[string]chan string),
		handlers: make([]handlerFunc, 0),
		started:  false,
		stop:     make(chan struct{}),
	}
}

func (conveyer *Conveyer) RegisterDecorator(
	decorator func(context.Context, chan string, chan string) error,
	input string,
	output string,
) {
	if decorator == nil {
		return
	}

	conveyer.registerHandler([]string{input, output}, func(channels []chan string) handlerFunc {
		return func(ctx context.Context) error {
			return decorator(ctx, channels[0], channels[1])
		}
	})
}

func (conveyer *Conveyer) RegisterMultiplexer(
	multiplexer func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	if multiplexer == nil {
		return
	}

	channelNames := append([]string(nil), inputs...)
	channelNames = append(channelNames, output)

	conveyer.registerHandler(channelNames, func(channels []chan string) handlerFunc {
		return func(ctx context.Context) error {
			return multiplexer(ctx, channels[:len(channels)-1], channels[len(channels)-1])
		}
	})
}

func (conveyer *Conveyer) RegisterSeparator(
	separator func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	if separator == nil {
		return
	}

	channelNames := make([]string, 0, len(outputs)+1)
	channelNames = append(channelNames, input)
	channelNames = append(channelNames, outputs...)

	conveyer.registerHandler(channelNames, func(channels []chan string) handlerFunc {
		return func(ctx context.Context) error {
			return separator(ctx, channels[0], channels[1:])
		}
	})
}

func (conveyer *Conveyer) registerHandler(
	channelNames []string,
	createHandler func([]chan string) handlerFunc,
) {
	conveyer.mu.Lock()
	defer conveyer.mu.Unlock()

	if conveyer.started {
		return
	}

	channels := make([]chan string, len(channelNames))
	for index, name := range channelNames {
		channels[index] = conveyer.create(name)
	}

	conveyer.handlers = append(conveyer.handlers, createHandler(channels))
}

func (conveyer *Conveyer) create(name string) chan string {
	channel, exists := conveyer.channels[name]
	if exists {
		return channel
	}

	channel = make(chan string, conveyer.size)
	conveyer.channels[name] = channel

	return channel
}
