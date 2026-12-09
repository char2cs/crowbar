package lock

type RuleOn string

type Effect string

const (
	OnMove      RuleOn = "move"
	OnFileWrite RuleOn = "file-write"
	EffectRun   Effect = "run"
	EffectDeny  Effect = "deny"
)

type Rule struct {
	On     RuleOn
	Effect Effect
	Reason string
	Then   string
}
