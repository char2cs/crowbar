package check

type Reporter interface {
	Helper()
	TempDir() string
	Fatalf(
		format string,
		args ...any,
	)
}
