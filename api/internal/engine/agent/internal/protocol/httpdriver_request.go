package protocol

type HTTPDriverRequest struct {
	Method   string
	Path     string
	Body     any
	Capture  map[string]string
	OKStatus []int
}
