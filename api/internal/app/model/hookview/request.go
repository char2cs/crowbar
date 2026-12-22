package hookview

type Request struct {
	Token    string
	RunnerID string
	Provider string
	Event    string
	Body     []byte
}
