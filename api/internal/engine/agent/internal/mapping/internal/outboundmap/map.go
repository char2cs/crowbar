package outboundmap

type Map interface {
	Call(
		canonical string,
		values map[string]string,
	) (
		wireEvent string,
		send map[string]string,
		ok bool,
	)
	Typed(
		canonical string,
		values map[string]string,
		literals Literals,
	) (
		wireEvent string,
		send map[string]any,
		ok bool,
	)
}
