package semtok

type serverResult struct {
	ResultID string   `json:"resultId"`
	Data     []uint32 `json:"data"`
	Edits    *[]Edit  `json:"edits"`
}
