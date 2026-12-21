package reply

type AnswerRequest struct {
	Thread  string
	Choice  string
	Options []string
	Reason  string
	Content []byte
}
