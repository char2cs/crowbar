package deadletter

type deadletterCall struct {
	runnerID string
	provider string
	event    string
	Raw      []byte
}
