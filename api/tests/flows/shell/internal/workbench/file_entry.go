package workbench

type FileEntry struct {
	Path   string `json:"path"`
	Name   string `json:"name"`
	Depth  int    `json:"depth"`
	Kind   string `json:"kind"`
	Status string `json:"status"`
}
