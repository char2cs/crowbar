package provider

const TerminalNoticeUsageLimit = "usage_limit"

type TerminalNotice struct {
	Kind string

	Needle string

	Text string

	EndsTurn bool
}
