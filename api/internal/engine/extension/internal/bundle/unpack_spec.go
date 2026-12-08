package bundle

type UnpackSpec struct {
	ID      string
	Version string
	Wasm    string
	Files   map[string]string
}
