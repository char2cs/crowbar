package spec

const TerminalNoticeUsageLimit = "usage_limit"

type TerminalNoticeSpec struct {
	Kind     string `yaml:"kind"`
	Anchor   string `yaml:"anchor"`
	Needle   string `yaml:"needle"`
	EndsTurn bool   `yaml:"ends_turn"`
}

func KnownTerminalNoticeKind(kind string) bool {
	return kind == TerminalNoticeUsageLimit
}
