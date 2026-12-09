package prompt

type Screens interface {
	Screen(
		sessionID string,
	) (
		Screen,
		error,
	)
}
