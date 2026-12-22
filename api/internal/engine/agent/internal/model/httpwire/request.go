package httpwire

type Request struct {
	Method   string
	Path     string
	Body     any
	Capture  map[string]string
	OKStatus []int
}
