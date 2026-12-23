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
	stopOnce sync.Once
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
		stopOnce: sync.Once{},
	}
}

func (conveyer *Conveyer) RegisterDecorator(
	decorator func(context.Context, chan string, chan string) error,
	input string,
	output string,
) error {
	if decorator == nil {
		return nil
	}

	return conveyer.registerHandler(func() handlerFunc {
		inputChannel := conveyer.create(input)
		outputChannel := conveyer.create(output)

		return func(ctx context.Context) error {
			return decorator(ctx, inputChannel, outputChannel)
		}
	})
}

func (conveyer *Conveyer) RegisterMultiplexer(
	multiplexer func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) error {
	if multiplexer == nil {
		return nil
	}

	return conveyer.registerHandler(func() handlerFunc {
		inputChannels := make([]chan string, len(inputs))
		for index, name := range inputs {
			inputChannels[index] = conveyer.create(name)
		}

		outputChannel := conveyer.create(output)

		return func(ctx context.Context) error {
			return multiplexer(ctx, inputChannels, outputChannel)
		}
	})
}

func (conveyer *Conveyer) RegisterSeparator(
	separator func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) error {
	if separator == nil {
		return nil
	}

	return conveyer.registerHandler(func() handlerFunc {
		inputChannel := conveyer.create(input)
		outputChannels := make([]chan string, len(outputs))

		for index, name := range outputs {
			outputChannels[index] = conveyer.create(name)
		}

		return func(ctx context.Context) error {
			return separator(ctx, inputChannel, outputChannels)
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
	handlerErrors := make(chan error, len(handlers))

	var workerGroup sync.WaitGroup

	workerGroup.Add(len(handlers))

	for _, handler := range handlers {
		go func(currentHandler handlerFunc) {
			defer workerGroup.Done()

			handlerErrors <- currentHandler(runContext)
		}(handler)
	}

	var runError error

	completedHandlers := 0
	waiting := true

	for completedHandlers < len(handlers) && waiting {
		select {
		case handlerError := <-handlerErrors:
			completedHandlers++

			if handlerError != nil {
				runError = handlerError
				waiting = false
			}
		case <-ctx.Done():
			waiting = false
		}
	}

	cancel()
	conveyer.stopSending()
	workerGroup.Wait()
	conveyer.closeChannels()

	if runError != nil {
		return fmt.Errorf("handler error: %w", runError)
	}

	return nil
}

func (conveyer *Conveyer) stopSending() {
	conveyer.stopOnce.Do(func() {
		close(conveyer.stop)
	})
}

func (conveyer *Conveyer) closeChannels() {
	conveyer.stopSending()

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

func (conveyer *Conveyer) registerHandler(createHandler func() handlerFunc) error {
	conveyer.mu.Lock()
	defer conveyer.mu.Unlock()

	if conveyer.started {
		return ErrAlreadyRun
	}

	conveyer.handlers = append(conveyer.handlers, createHandler())

	return nil
}
