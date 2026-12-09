package discard

type Operation interface {
	SaveState(state string)
	Finish(failure error) error
}
