package killwrite

type Operation struct {
	ID    string `json:"id"`
	Kind  string `json:"kind"`
	State string `json:"state"`
}

func (o Operation) Unfinished() bool {
	return o.State == stateAccepted || o.State == stateRunning
}
