package conn

type HandlerHub interface {
	Open(
		c *Connection,
	) (
		DispatchSession,
		error,
	)
}
