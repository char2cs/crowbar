package reply

func New(
	answerer Answerer,
) Answers {
	return &answerService{answerer: answerer}
}
