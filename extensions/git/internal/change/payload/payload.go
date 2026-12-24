package payload

type Payload struct {
	Branch  string         `json:"branch"`
	Title   string         `json:"title"`
	Parent  *string        `json:"parent"`
	Files   []File         `json:"files"`
	Threads map[string]int `json:"threads"`
	Merge   *MergeBox      `json:"merge"`
	Error   *string        `json:"error"`
}
