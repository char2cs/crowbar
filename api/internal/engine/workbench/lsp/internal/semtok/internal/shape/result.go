package shape

type Result struct {
	ResultID string   `json:"resultId"`
	Data     []uint32 `json:"data"`
	Edits    *[]Edit  `json:"edits"`
}
