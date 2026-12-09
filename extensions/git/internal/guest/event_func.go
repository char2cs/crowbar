package guest

type EventFunc func(
	call Call,
	event Event,
) error
