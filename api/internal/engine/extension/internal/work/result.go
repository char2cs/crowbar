package work

type Result struct {
	Outcome     Outcome
	Code        *int
	Reason      string
	OutputBytes int64
	LogBytes    int64
}
