package turnstate

type Interrupt interface {
	TakeInterrupted() (
		lastEvent string,
		interrupted bool,
	)
}
