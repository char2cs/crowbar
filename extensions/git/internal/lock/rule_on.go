package lock

type RuleOn string

const (
	OnMove      RuleOn = "move"
	OnFileWrite RuleOn = "file-write"
)
