package migration

const legacyEntityWorkspace = "workspace"

type legacyEntityRef struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
}
