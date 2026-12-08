package bundle

import "strings"

const pointerSeparator = "\n"

type bundlePointer struct {
	current  string
	previous string
}

func (p bundlePointer) encode() []byte {
	return []byte(p.current + pointerSeparator + p.previous + pointerSeparator)
}

func parseBundlePointer(
	data []byte,
) bundlePointer {
	current, rest, _ := strings.Cut(string(data), pointerSeparator)
	previous, _, _ := strings.Cut(rest, pointerSeparator)
	return bundlePointer{current: current, previous: previous}
}
