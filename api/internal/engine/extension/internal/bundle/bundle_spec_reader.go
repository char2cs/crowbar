package bundle

type bundleSpecReader interface {
	Decode(manifest []byte) (UnpackSpec, error)
}
