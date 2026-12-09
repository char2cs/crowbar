package lock

type Rule struct {
	On     RuleOn
	Effect Effect
	Reason string
	Then   string
}
