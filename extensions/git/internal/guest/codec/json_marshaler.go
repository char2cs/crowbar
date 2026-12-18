package codec

type jsonMarshaler interface {
	MarshalJSON() ([]byte, error)
}
