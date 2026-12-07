package tool

type closedLoader func(
	url string,
) (
	document any,
	err error,
)

func (load closedLoader) Load(
	url string,
) (
	document any,
	err error,
) {
	return load(url)
}

func refuseRemote(
	url string,
) (
	document any,
	err error,
) {
	return nil, invalidf(reasonRemoteRef, url)
}
