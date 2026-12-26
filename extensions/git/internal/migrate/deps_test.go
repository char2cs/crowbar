package migrate_test

type Reporter interface {
	Helper()
	Fatalf(
		format string,
		args ...any,
	)
}

func RequireEqual[T comparable](
	t Reporter,
	got T,
	want T,
) {
	t.Helper()
	if got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}
