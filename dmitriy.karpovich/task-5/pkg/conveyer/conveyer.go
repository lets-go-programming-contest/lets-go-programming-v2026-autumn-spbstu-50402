package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

const Undefined = "undefined"

var (
	ErrNoChannels    = errors.New("chan not found")
	ErrChannelClosed = errors.New("conveyer stopped")
	ErrAlreadyRun    = errors.New("conveyer has already been run")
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

func (conveyer *Conveyer) Send(input string, data string) error {
	channel, exists := conveyer.findChannel(input)
	if !exists {
		return ErrNoChannels
	}

	conveyer.sendMu.RLock()
	defer conveyer.sendMu.RUnlock()

	select {
	case <-conveyer.stop:
		return ErrChannelClosed
	default:
	}

	select {
	case channel <- data:
		return nil
	case <-conveyer.stop:
		return ErrChannelClosed
	}
}

func (conveyer *Conveyer) Recv(output string) (string, error) {
	channel, exists := conveyer.findChannel(output)
	if !exists {
		return "", ErrNoChannels
	}

	value, ok := <-channel
	if !ok {
		return Undefined, nil
	}

	return value, nil
}

func (conveyer *Conveyer) Run(ctx context.Context) error {
	conveyer.mu.Lock()
	if conveyer.started {
		conveyer.mu.Unlock()

		return ErrAlreadyRun
	}

	conveyer.started = true
	handlers := append([]handlerFunc(nil), conveyer.handlers...)
	conveyer.mu.Unlock()

	runContext, cancel := context.WithCancel(ctx)
	results := make(chan error, len(handlers))

	var workerGroup sync.WaitGroup

	workerGroup.Add(len(handlers))

	for _, handler := range handlers {
		go func(currentHandler handlerFunc) {
			defer workerGroup.Done()

			results <- currentHandler(runContext)
		}(handler)
	}

	var runError error

	completedHandlers := 0
	waiting := true

	for completedHandlers < len(handlers) && waiting {
		select {
		case handlerError := <-results:
			completedHandlers++

			if handlerError != nil {
				runError = handlerError

				cancel()

				waiting = false
			}

		case <-ctx.Done():
			cancel()

			waiting = false
		}
	}

	cancel()
	workerGroup.Wait()
	conveyer.closeChannels()

	if runError != nil {
		return fmt.Errorf("handler error: %w", runError)
	}

	return nil
}

func (conveyer *Conveyer) closeChannels() {
	close(conveyer.stop)

	conveyer.sendMu.Lock()
	defer conveyer.sendMu.Unlock()

	conveyer.mu.Lock()
	defer conveyer.mu.Unlock()

	for _, channel := range conveyer.channels {
		close(channel)
	}
}

func (conveyer *Conveyer) findChannel(name string) (chan string, bool) {
	conveyer.mu.RLock()
	defer conveyer.mu.RUnlock()

	channel, exists := conveyer.channels[name]

	return channel, exists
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
