package mcp_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBrowserPointer_SummaryHeader(t *testing.T) {
	long := strings.Repeat("q", 250)
	access := &fakeBrowser{
		tabs:  []fakeTab{{id: "b-1", thread: "a", url: "u"}},
		reply: `{"items":[{"found":false}]}`,
	}
	line := `⌖data {"v":1,"tab":"b-1","url":"u","title":"` + strings.Repeat("t", 70) + `","kind":"text","quote":"` + long + `","items":[{"tag":"p"}]}`

	out, err := callBrowser(access, "browser_resolve", resolveArgs(line, ""))

	require.NoError(t, err)
	require.Contains(t, out, `text · u · tab b-1 · "`+strings.Repeat("t", 60)+`…"`)
	require.Contains(t, out, "\nquote: \""+strings.Repeat("q", 200)+"…\"")
}

func TestBrowserPointer_UnknownTabEchoesLabels(t *testing.T) {
	access := &fakeBrowser{}

	out, err := callBrowser(access, "browser_resolve", resolveArgs(pointerLine("b-1", "u", "multi", `{"tag":"a","name":"One"}`, `{"tag":"b"}`), ""))

	require.NoError(t, err)
	require.Contains(t, out, `it pointed at: a "One"; b`)
}
