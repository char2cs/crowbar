package guest

type FollowUp struct {
	Kind   FollowUpKind
	Target string
	Value  string
	Params map[string]string
}
