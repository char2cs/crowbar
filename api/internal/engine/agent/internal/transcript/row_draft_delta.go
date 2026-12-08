package transcript

type RowDraftDelta struct {
	TurnID   string
	Scope    string
	ID       string
	Kind     string
	Index    int
	Numbered bool
	Replace  bool
	Text     string
}
