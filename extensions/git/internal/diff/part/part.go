package part

type Part struct {
	Offset   int `json:"offset"`
	Lines    int `json:"lines"`
	OldStart int `json:"oldStart"`
	NewStart int `json:"newStart"`
	Context  int `json:"context"`
	Added    int `json:"added"`
	Removed  int `json:"removed"`
}
