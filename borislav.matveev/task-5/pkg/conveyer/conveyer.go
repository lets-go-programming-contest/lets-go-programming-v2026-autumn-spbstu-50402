package conveyer

type Conveyer struct {
	size     int
	channels map[string]chan string
}

func New(size int) *Conveyer {
	var pipeline Conveyer

	pipeline.size = size
	pipeline.channels = make(map[string]chan string)

	return &pipeline
}

func (c *Conveyer) channel(name string) chan string {
	if c.channels[name] == nil {
		c.channels[name] = make(chan string, c.size)
	}

	return c.channels[name]
}
