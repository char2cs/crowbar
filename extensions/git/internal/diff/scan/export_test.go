package scan

import "testing"

func OutlineOf(
	t testing.TB,
	text string,
) []FileOutline {
	t.Helper()
	outline := NewOutline()
	for rest := text; rest != ""; {
		size := min(7, len(rest))
		if _, err := outline.Write([]byte(rest[:size])); err != nil {
			t.Fatal(err)
		}
		rest = rest[size:]
	}
	return outline.Outline().Files()
}
