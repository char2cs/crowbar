package transcript

type RowUnrecorded struct {
	Answers   []RowDraftText
	Reasoning []RowDraftText
	Diff      []RowDraftText
}
