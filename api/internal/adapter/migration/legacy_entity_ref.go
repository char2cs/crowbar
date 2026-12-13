package migration

const legacyEntityChat = "chat"

type legacyEntityRef struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
}
