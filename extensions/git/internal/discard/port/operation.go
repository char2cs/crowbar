package port

type Operation interface {
	SaveState(state string)
	Finish(failure error) error
}
