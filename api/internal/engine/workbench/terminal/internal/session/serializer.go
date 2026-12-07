package session

type Serializer interface {
	Serialize(
		screen Screen,
	) []byte
}
