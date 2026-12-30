package request

type Remark struct {
	Path string `json:"path"`
	Line int    `json:"line"`
	Text string `json:"text"`
}
