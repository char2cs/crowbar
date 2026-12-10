package hook

type Request struct {
	Token    string
	Server   string
	RunnerID string
	Provider string
	Event    string
	Body     []byte
}
