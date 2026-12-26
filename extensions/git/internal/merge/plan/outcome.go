package plan

type Outcome struct {
	ConflictsPending bool
	ConflictFiles    int
	Stuck            bool
	ParentTip        string
}
