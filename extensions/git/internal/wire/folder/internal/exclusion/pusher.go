package exclusion

type Pusher interface {
	SetIgnorePatterns(
		space string,
		key string,
		patterns []string,
	) error
}
