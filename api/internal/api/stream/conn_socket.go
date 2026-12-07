package stream

type ConnSocket interface {
	ReadJSON(
		v any,
	) error
	WriteJSON(
		v any,
	) error
	CloseWith(
		code int,
		reason string,
	) error
}
