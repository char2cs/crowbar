package schedule

type advance bool

const (
	fetchOnly       advance = false
	fetchAndAdvance advance = true
)
