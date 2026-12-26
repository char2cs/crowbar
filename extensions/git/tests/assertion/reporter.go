package assertion

type Reporter interface {
	Helper()
	TempDir() string
	Fatalf(
		format string,
		args ...any,
	)
}
