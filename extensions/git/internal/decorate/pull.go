package decorate

type Pull string

const (
	PullNone   Pull = ""
	PullOpen   Pull = "open"
	PullMerged Pull = "merged"
	PullClosed Pull = "closed"
)
