package guest

type ActionFunc func(
	call Call,
	values string,
) (ActionResult, error)
