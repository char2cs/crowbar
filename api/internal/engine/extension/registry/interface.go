package registry

type Interface struct {
	Ref       string
	Functions []Function
	Events    []Event
}
