package registry

type Interface struct {
	Ref       string
	Functions []string
	Events    []Event
}
