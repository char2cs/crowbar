package fake

type Reporter interface {
	Helper()
	Fatalf(
		format string,
		args ...any,
	)
}
