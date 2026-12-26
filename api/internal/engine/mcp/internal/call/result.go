package call

type Result struct {
	Content []any `json:"content"`
	IsError bool  `json:"isError"`
}
