package expect

type Reporter interface {
	Helper()
	Fatalf(format string, args ...any)
	TempDir() string
}
