package transcript

type lockEntry struct {
	held chan struct{}
	refs int
}
