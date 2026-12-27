package health

type Health struct {
	State   State
	Reason  string
	Stopped []StoppedJob
}
