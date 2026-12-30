package graph

type Question struct {
	Query     string `json:"query"`
	Variables struct {
		Owner  string   `json:"owner"`
		Name   string   `json:"name"`
		States []string `json:"states"`
		After  *string  `json:"after"`
	} `json:"variables"`
}
