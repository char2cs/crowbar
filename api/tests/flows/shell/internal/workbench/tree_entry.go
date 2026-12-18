package workbench

type TreeEntry struct {
	ID       string   `json:"id"`
	Label    string   `json:"label"`
	Depth    int      `json:"depth"`
	State    []string `json:"state"`
	Activity string   `json:"activity"`
}
