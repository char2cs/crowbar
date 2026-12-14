package extkit

type rerunFolder struct {
	ID       string `json:"id"`
	Owner    string `json:"owner"`
	OwnerKey string `json:"ownerKey"`
	Detached bool   `json:"detached"`
	State    struct {
		Kind string `json:"kind"`
	} `json:"state"`
}
