package prompt

type TermwaitScreens interface {
	Screen(
		sessionID string,
		since uint64,
	) (
		text string,
		gen uint64,
		changed bool,
	)
}
