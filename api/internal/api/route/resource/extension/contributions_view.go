package extension

type contributionsView struct {
	Cursor     uint64      `json:"cursor"`
	Extensions []entryView `json:"extensions"`
}
