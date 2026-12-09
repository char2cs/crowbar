package guest

type ToolFunc func(
	call Call,
	args string,
) (ToolOutcome, error)
