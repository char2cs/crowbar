package model

type Serializer interface {
	Serialize(
		m TerminalModel,
	) []byte
}
