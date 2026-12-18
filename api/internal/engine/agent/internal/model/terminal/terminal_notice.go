package terminal

const NoticeUsageLimit = "usage_limit"

type Notice struct {
	Kind string

	Needle string

	Text string

	EndsTurn bool
}
