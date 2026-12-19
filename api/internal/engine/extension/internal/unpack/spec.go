package unpack

type Spec struct {
	ID      string
	Version string
	Wasm    string
	Files   map[string]string
}
