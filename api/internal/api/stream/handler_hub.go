package stream

type HandlerHub interface {
	Open(
		c *Connection,
	) (
		DispatchSession,
		error,
	)
}
