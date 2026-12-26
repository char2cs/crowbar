package link

type Departure interface {
	Gone() <-chan struct{}
	Detach()
	Detached() bool
}
