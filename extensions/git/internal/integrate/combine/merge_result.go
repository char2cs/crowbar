package combine

type MergeResult struct {
	ConflictsPending bool
	ParentTip        string
	Refusal          string
}
