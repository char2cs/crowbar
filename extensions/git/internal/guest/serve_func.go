package guest

type ServeFunc func(
	call Call,
	args string,
) (string, error)
