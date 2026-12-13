package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"time"

	"github.com/R0me0Star/task-5/pkg/conveyer"
	"github.com/R0me0Star/task-5/pkg/handlers"
)

const (
	inputChan     = "input"
	decoratedChan = "decorated"
	outputChan    = "output"
	undefinedData = "undefined"
)

func main() {
	timeout := flag.Duration("timeout", time.Second, "conveyer run timeout")
	flag.Parse()

	messages := flag.Args()
	if len(messages) == 0 {
		messages = []string{"first", "second", "decorated: third", "fourth no multiplexer", "fifth"}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	ctx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()

	if err := run(ctx, messages); err != nil {
		panic(err)
	}
}

func run(ctx context.Context, messages []string) error {
	conv := newConveyer(len(messages))

	for _, message := range messages {
		if err := conv.Send(inputChan, message); err != nil {
			return fmt.Errorf("send message: %w", err)
		}
	}

	done := make(chan error, 1)

	go func() {
		done <- conv.Run(ctx)
	}()

	if err := printResults(conv); err != nil {
		return err
	}

	return <-done
}

func newConveyer(size int) *conveyer.Conveyer {
	conv := conveyer.New(size)
	parts := []string{"part-1", "part-2"}

	conv.RegisterDecorator(handlers.PrefixDecoratorFunc, inputChan, decoratedChan)
	conv.RegisterSeparator(handlers.SeparatorFunc, decoratedChan, parts)
	conv.RegisterMultiplexer(handlers.MultiplexerFunc, parts, outputChan)

	return conv
}

func printResults(conv *conveyer.Conveyer) error {
	for {
		data, err := conv.Recv(outputChan)
		if err != nil {
			return fmt.Errorf("receive result: %w", err)
		}

		if data == undefinedData {
			return nil
		}

		if _, err := fmt.Fprintln(os.Stdout, data); err != nil {
			return fmt.Errorf("print result: %w", err)
		}
	}
}
