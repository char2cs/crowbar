package killwrite

const kindThreadCreate = "thread.create"

type Operation struct {
	ID     string `json:"id"`
	Kind   string `json:"kind"`
	State  string `json:"state"`
	Thread string `json:"threadId"`
}

func (o Operation) Unfinished() bool {
	return o.State == stateAccepted || o.State == stateRunning
}
