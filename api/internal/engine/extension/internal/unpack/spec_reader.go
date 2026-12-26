package unpack

type SpecReader interface {
	Decode(manifest []byte) (Spec, error)
}
