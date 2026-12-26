package codec

type jsonUnmarshaler interface {
	UnmarshalJSON([]byte) error
}
