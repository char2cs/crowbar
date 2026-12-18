package invocation

import "slices"

type Arguments []string

func (a Arguments) Starts(prefix ...string) bool {
	return len(a) >= len(prefix) && slices.Equal(a[:len(prefix)], prefix)
}

func (a Arguments) Flag(
	name string,
	fallback string,
) string {
	at := slices.Index(a, name)
	if at < 0 || at+1 >= len(a) {
		return fallback
	}
	return a[at+1]
}

func (a Arguments) At(
	position int,
) string {
	if position >= len(a) {
		return ""
	}
	return a[position]
}
