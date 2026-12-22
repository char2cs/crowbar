package install

type Installed struct {
	ID      string `json:"id"`
	Version string `json:"version"`
	State   string `json:"state"`
}
