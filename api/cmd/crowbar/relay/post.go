package relay

type post func(
	path string,
	body any,
) (
	status int,
	raw []byte,
	err error,
)
