package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Jaroslaw-super1/task-5/pkg/conveyer"
	"github.com/Jaroslaw-super1/task-5/pkg/handlers"
)

const (
	channelBufferSize = 4
	outputMessages    = 4
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pipeline := conveyer.New(channelBufferSize)
	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "in", "decorated")
	pipeline.RegisterSeparator(handlers.SeparatorFunc, "decorated", []string{"left", "right"})
	pipeline.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"left", "right"}, "merged")
	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "merged", "out")

	runResult := make(chan error, 1)
	go func() {
		runResult <- pipeline.Run(ctx)
	}()

	input := []string{"one", "two", "no multiplexer", "decorated: three", "four"}
	for _, value := range input {
		if err := pipeline.Send("in", value); err != nil {
			log.Println("send error:", err)

			stop()
			<-runResult

			return
		}
	}

	for range outputMessages {
		value, err := pipeline.Recv("out")
		if err != nil {
			log.Println("recv error:", err)

			break
		}

		log.Println(value)
	}

	stop()

	if err := <-runResult; err != nil {
		log.Println("run error:", err)
	}

	value, err := pipeline.Recv("out")
	if err != nil {
		log.Println("recv error:", err)

		return
	}

	log.Println("after stop:", value)
}
