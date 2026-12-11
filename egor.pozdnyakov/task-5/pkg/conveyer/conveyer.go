package conveyer

import (
	"errors"
	"fmt"
	"sync"
)

const undefinedData = "undefined"

var ErrChanNotFound = errors.New("chan not found")

type Conveyer struct {
	size     int
	mu       sync.RWMutex
	channels map[string]chan string
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		mu:       sync.RWMutex{},
		channels: make(map[string]chan string),
	}
}

func (c *Conveyer) Send(input string, data string) error {
	channel, err := c.find(input)
	if err != nil {
		return err
	}

	channel <- data

	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	channel, err := c.find(output)
	if err != nil {
		return "", err
	}

	data, ok := <-channel
	if !ok {
		return undefinedData, nil
	}

	return data, nil
}

func (c *Conveyer) find(name string) (chan string, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	channel, ok := c.channels[name]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrChanNotFound, name)
	}

	return channel, nil
}
