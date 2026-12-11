package mcp_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBrowserPointerItem_Label(t *testing.T) {
	long := strings.Repeat("é", 70)
	tests := []struct {
		name string
		item string
		want string
	}{
		{"name wins", `{"tag":"a","name":"Home","text":"ignored"}`, `1 a "Home": gone`},
		{"text when no name", `{"tag":"p","text":"body"}`, `1 p "body": gone`},
		{"tag only", `{"tag":"div"}`, `1 div: gone`},
		{"long names are cut on runes", `{"tag":"p","name":"` + long + `"}`, `1 p "` + strings.Repeat("é", 60) + `…": gone`},
		{"an unreadable item has no label", `"x"`, `1 : gone`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			access := &fakeBrowser{
				tabs:  []fakeTab{{id: "b-1", thread: "a", url: "u"}},
				reply: `{"items":[{"found":false}]}`,
			}

			out, err := callBrowser(access, "browser_resolve", resolveArgs(pointerLine("b-1", "u", "element", tc.item), ""))

			require.NoError(t, err)
			require.Contains(t, out, tc.want)
		})
	}
}
