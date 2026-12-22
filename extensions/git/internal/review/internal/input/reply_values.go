package input

type ReplyValues struct {
	ThreadValues
	Author  string `json:"author"`
	IsAgent bool   `json:"isAgent"`
	Body    string `json:"body"`
}
