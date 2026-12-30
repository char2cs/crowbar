package request

type Numbered struct {
	Repository string `json:"repository"`
	Number     int    `json:"number"`
}
