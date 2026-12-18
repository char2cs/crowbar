package verdict

type Denial interface {
	error
	denial()
}
