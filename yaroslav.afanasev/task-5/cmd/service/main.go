package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/Jaroslaw-super1/task-5/pkg/conveyer"
	"github.com/Jaroslaw-super1/task-5/pkg/handlers"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pipeline := conveyer.New(4)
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
			fmt.Println("send error:", err)
			stop()
			<-runResult
			return
		}
	}

	for i := 0; i < 4; i++ {
		value, err := pipeline.Recv("out")
		if err != nil {
			fmt.Println("recv error:", err)
			break
		}
		fmt.Println(value)
	}

	stop()

	if err := <-runResult; err != nil {
		fmt.Println("run error:", err)
	}

	if value, err := pipeline.Recv("out"); err != nil {
		fmt.Println("recv error:", err)
	} else {
		fmt.Println("after stop:", value)
	}
}
