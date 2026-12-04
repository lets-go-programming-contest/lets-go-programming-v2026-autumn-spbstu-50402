package main

import (
	"context"
	"time"

	"github.com/Alastor20/task-5/pkg/conveyer"
	"github.com/Alastor20/task-5/pkg/handlers"
)

const (
	shutdownDelay = 200 * time.Millisecond
	bufferSize    = 5
)

func main() {
	conv := conveyer.New(bufferSize)

	conv.RegisterDecorator(handlers.PrefixDecoratorFunc, "in", "dec")
	conv.RegisterSeparator(handlers.SeparatorFunc, "dec", []string{"out1", "out2"})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		_ = conv.Send("in", "hello")
		_ = conv.Send("in", "world")

		time.Sleep(shutdownDelay)
		cancel()
	}()

	_ = conv.Run(ctx)
	_, _ = conv.Recv("out1")
	_, _ = conv.Recv("out2")
	_, _ = conv.Recv("out1")
}
