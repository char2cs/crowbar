package transcript

type deadletterCall struct {
	runnerID string
	provider string
	event    string
	raw      []byte
}
