package request

type Change struct {
	Repository string   `json:"repository"`
	Number     int      `json:"number"`
	Commit     string   `json:"commit"`
	Text       string   `json:"text"`
	Labels     []string `json:"labels"`
	On         string   `json:"on"`
}
