package relay

type relayPost func(
	path string,
	body any,
) (
	status int,
	raw []byte,
	err error,
)
