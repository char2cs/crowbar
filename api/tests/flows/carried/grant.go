package carried

type Grant struct {
	Extension  string `json:"extension"`
	Capability string `json:"capability"`
	State      string `json:"state"`
}
