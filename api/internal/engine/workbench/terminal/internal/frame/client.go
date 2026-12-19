package frame

const clientBuffer = 256

type Client struct {
	send chan Output
}

func NewClient() *Client {
	return &Client{send: make(chan Output, clientBuffer)}
}

func (c *Client) Frames() <-chan Output {
	return c.send
}

func (c *Client) Queue(
	frame Output,
) {
	c.send <- frame
}
