package render

type ChangedFrame struct {
	Workspace string            `json:"workspace"`
	Viewed    map[string]string `json:"viewed"`
}
