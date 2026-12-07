package search

const (
	ruleOnFileWrite = "file-write"
	effectDeny      = "deny"
)

type Rule struct {
	On     string
	Effect string
	Reason string
}
