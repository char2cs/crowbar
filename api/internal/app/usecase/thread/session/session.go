package session

func New(
	resumer Resumer,
) Sessions {
	return &sessionService{resumer: resumer}
}
