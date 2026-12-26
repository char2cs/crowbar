package terminal

const NoticeUsageLimit = "usage_limit"

type NoticeSpec struct {
	Kind     string `yaml:"kind"`
	Anchor   string `yaml:"anchor"`
	Needle   string `yaml:"needle"`
	EndsTurn bool   `yaml:"ends_turn"`
}

func KnownNoticeKind(kind string) bool {
	return kind == NoticeUsageLimit
}
