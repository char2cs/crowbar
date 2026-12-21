package source

type Screens interface {
	Screen(
		sessionID string,
		since uint64,
	) (
		text string,
		gen uint64,
		changed bool,
	)
}
