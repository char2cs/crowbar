package request

type Branch struct {
	Repository string `json:"repository"`
	Branch     string `json:"branch"`
}
