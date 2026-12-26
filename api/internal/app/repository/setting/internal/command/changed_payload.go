package command

type changedPayload struct {
	Key   string `json:"key"`
	Space string `json:"space,omitempty"`
	Value string `json:"value"`
}
