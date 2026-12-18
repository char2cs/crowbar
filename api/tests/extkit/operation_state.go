package extkit

type operationState struct {
	ID    string `json:"id"`
	State string `json:"state"`
}

func (o operationState) open() bool {
	return o.State == operationAccepted || o.State == operationRunning
}
