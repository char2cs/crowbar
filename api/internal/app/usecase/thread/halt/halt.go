package halt

func New(
	stopper Stopper,
) Halts {
	return &haltService{stopper: stopper}
}
