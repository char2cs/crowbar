package verdict

type Denial interface {
	error
	Detail() string
}
