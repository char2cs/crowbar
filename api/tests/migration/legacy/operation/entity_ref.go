package operation

const EntityWorkspace = "workspace"

type EntityRef struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
}
