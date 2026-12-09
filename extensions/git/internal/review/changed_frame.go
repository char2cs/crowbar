package review

type changedFrame struct {
	Workspace string            `json:"workspace"`
	Viewed    map[string]string `json:"viewed"`
}
