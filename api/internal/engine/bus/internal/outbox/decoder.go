package outbox

type Decoder interface {
	Decode(
		raw []byte,
	) (
		header Header,
		err error,
	)
}
