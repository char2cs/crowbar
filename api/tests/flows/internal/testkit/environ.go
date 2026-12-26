package testkit

type Environ map[string]string

func (e Environ) Lookup(
	name string,
) (
	value string,
	found bool,
) {
	value, found = e[name]
	return value, found
}

func (e Environ) Get(
	name string,
) string {
	return e[name]
}
