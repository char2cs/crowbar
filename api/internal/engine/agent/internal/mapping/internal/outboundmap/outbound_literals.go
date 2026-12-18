package outboundmap

type Literals map[string]struct{}

func (l Literals) Captured(
	name string,
	values map[string]string,
) bool {
	_, declared := l[name]
	return declared && values[name] != ""
}
