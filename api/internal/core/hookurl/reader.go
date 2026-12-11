package hookurl

type Reader func(home string) (string, error)

func NewReader() Reader {
	return Read
}

func (r Reader) Read(
	home string,
) (
	string,
	error,
) {
	return r(home)
}
