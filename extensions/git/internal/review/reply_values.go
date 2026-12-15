package review

type replyValues struct {
	threadValues
	Author  string `json:"author"`
	IsAgent bool   `json:"isAgent"`
	Body    string `json:"body"`
}
