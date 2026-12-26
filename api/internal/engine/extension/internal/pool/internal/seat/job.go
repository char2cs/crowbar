package seat

type Job struct {
	Export  string
	Args    []any
	Done    chan struct{}
	Results []any
	Err     error
}
