package guest

type jsonUnmarshaler interface {
	UnmarshalJSON([]byte) error
}
