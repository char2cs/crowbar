package follow

type Up struct {
	Kind   UpKind
	Target string
	Value  string
	Params map[string]string
}
