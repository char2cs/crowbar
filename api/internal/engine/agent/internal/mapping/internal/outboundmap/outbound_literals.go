package outboundmap

type OutboundLiterals map[string]struct{}

func (l OutboundLiterals) Captured(
	name string,
	values map[string]string,
) bool {
	_, declared := l[name]
	return declared && values[name] != ""
}
