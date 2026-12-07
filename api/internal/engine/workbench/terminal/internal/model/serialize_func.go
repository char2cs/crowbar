package model

type serializeFunc func(m TerminalModel) []byte

func (f serializeFunc) Serialize(
	m TerminalModel,
) []byte {
	return f(m)
}
