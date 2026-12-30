package note

type Note struct {
	Path     string `json:"path"`
	Root     string `json:"root"`
	Branch   string `json:"branch"`
	Commit   string `json:"commit"`
	Detached bool   `json:"detached"`
}
