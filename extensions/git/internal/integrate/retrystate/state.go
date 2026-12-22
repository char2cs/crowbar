package retrystate

type state struct {
	Kind    string   `json:"kind"`
	Folders []string `json:"folders"`
}
