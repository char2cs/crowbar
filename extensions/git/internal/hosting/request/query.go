package request

type Query struct {
	Repository string   `json:"repository"`
	State      string   `json:"state"`
	Labels     []string `json:"labels"`
	Mine       bool     `json:"mine"`
}
