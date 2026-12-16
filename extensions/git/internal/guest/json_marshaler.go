package guest

type jsonMarshaler interface {
	MarshalJSON() ([]byte, error)
}
