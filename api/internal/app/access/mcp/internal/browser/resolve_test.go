package browser_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/browser"
)

const headingItem = `{"s":"section.summary > h2","tag":"h2","role":"heading","name":"Order summary","text":"Order summary","r":[640,300,420,30],"h":"Checkout","i":0}`

func pointerLine(
	tab string,
	url string,
	kind string,
	items ...string,
) string {
	return fmt.Sprintf(`⌖data {"v":1,"tab":%q,"url":%q,"title":"Checkout","kind":%q,"items":[%s],"more":0}`,
		tab, url, kind, strings.Join(items, ","))
}

func resolveArgs(
	pointer string,
	detail string,
) string {
	args := map[string]string{"pointer": pointer}
	if detail != "" {
		args["detail"] = detail
	}
	raw, _ := json.Marshal(args)
	return string(raw)
}

func TestBrowserResolve_RendersFoundAndGone(t *testing.T) {
	access := &fakeBrowser{
		tabs:  []fakeTab{{id: "b-1", thread: "a", url: "https://x.test"}},
		reply: `{"items":[{"found":true,"ref":"e7","matchedBy":"fingerprint","box":[1,2,3,4]},{"found":false}]}`,
	}
	pointer := "⌖ region \"Order summary\"\n 1 h2\n" + pointerLine("b-1", "https://x.test", "region", headingItem, `{"tag":"p","text":"gone"}`)

	text, err := callBrowser(access, "browser_resolve", resolveArgs("look at this:\n"+pointer+"\nthanks", ""))

	require.NoError(t, err)
	require.Contains(t, text, `1 h2 "Order summary": found e7 (fingerprint)`)
	require.Contains(t, text, `2 p "gone": gone`)
	require.Contains(t, text, `region · https://x.test · tab b-1 · "Checkout"`)
	require.NotContains(t, text, "navigated")
	require.Len(t, access.calls, 1)
	require.Equal(t, "resolve", access.calls[0].op)
	require.Equal(t, "b-1", access.calls[0].tab)
	require.JSONEq(t, `{"items":[`+headingItem+`,{"tag":"p","text":"gone"}],"detail":"refs"}`, access.calls[0].args)
}

func TestBrowserResolve_MultiplePointersEachResolve(t *testing.T) {
	access := &fakeBrowser{
		tabs:  []fakeTab{{id: "b-1", thread: "a", url: "https://x.test"}, {id: "b-2", thread: "a", url: "https://x.test"}},
		reply: `{"items":[{"found":true,"ref":"e3","matchedBy":"selector"}]}`,
	}
	text := pointerLine("b-1", "https://x.test", "element", headingItem) + "\njunk between\n" + pointerLine("b-2", "https://x.test", "element", headingItem) + "\r\n"

	out, err := callBrowser(access, "browser_resolve", resolveArgs(text, ""))

	require.NoError(t, err)
	require.Contains(t, out, "pointer 1:")
	require.Contains(t, out, "pointer 2:")
	require.Len(t, access.calls, 2)
	require.Equal(t, "b-2", access.calls[1].tab)
}

func TestBrowserResolve_NoteWhenThePageNavigated(t *testing.T) {
	access := &fakeBrowser{
		tabs:  []fakeTab{{id: "b-1", thread: "a", url: "https://x.test"}},
		reply: `{"items":[{"found":false}]}`,
	}

	out, err := callBrowser(access, "browser_resolve", resolveArgs(pointerLine("b-1", "https://stripe.com/checkout", "element", headingItem), ""))

	require.NoError(t, err)
	require.Contains(t, out, "note: the tab has navigated since the pick; now at https://x.test")
}

func TestBrowserResolve_MoreItemsAreReported(t *testing.T) {
	access := &fakeBrowser{
		tabs:  []fakeTab{{id: "b-1", thread: "a", url: "https://x.test"}},
		reply: `{"items":[]}`,
	}
	line := `⌖data {"v":1,"tab":"b-1","url":"https://x.test","kind":"multi","items":[{"tag":"li"}],"more":4}`

	out, err := callBrowser(access, "browser_resolve", resolveArgs(line, ""))

	require.NoError(t, err)
	require.Contains(t, out, "1 li: no answer")
	require.Contains(t, out, "(+4 more items were picked but not included)")
}

func TestBrowserResolve_BadInputIsAHelpfulError(t *testing.T) {
	many := make([]string, 11)
	for i := range many {
		many[i] = headingItem
	}
	tests := []struct {
		name string
		args string
		want string
	}{
		{"no data line", resolveArgs("just prose", ""), "no '⌖data"},
		{"bad json", resolveArgs("⌖data {nope", ""), "not valid JSON"},
		{"wrong version", resolveArgs(`⌖data {"v":2,"tab":"b-1","items":[{}]}`, ""), "version 2"},
		{"no tab", resolveArgs(`⌖data {"v":1,"items":[{}]}`, ""), "no tab id"},
		{"no items", resolveArgs(`⌖data {"v":1,"tab":"b-1","items":[]}`, ""), "no items"},
		{"too many", resolveArgs(pointerLine("b-1", "u", "multi", many...), ""), "limit is 10"},
		{"oversize", resolveArgs(strings.Repeat("a", 70<<10), ""), "limit is"},
		{"bad detail", resolveArgs("x", "bogus"), "detail must be"},
		{"forged scope", `{"pointer":"x","chatId":"chat-b"}`, "arguments are not valid"},
		{"not an object", `[]`, "arguments are not valid"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			access := &fakeBrowser{tabs: []fakeTab{{id: "b-1", thread: "a"}}}

			_, err := callBrowser(access, "browser_resolve", tc.args)

			require.ErrorContains(t, err, tc.want)
			require.Empty(t, access.calls)
		})
	}
}

func TestBrowserResolve_ForeignAndUnknownTabsAreIndistinguishable(t *testing.T) {
	access := &fakeBrowser{tabs: []fakeTab{{id: "mine", thread: "a"}, {id: "theirs", thread: "b"}}}
	resolve := func(tab string) string {
		out, err := callBrowser(access, "browser_resolve", resolveArgs(pointerLine(tab, "https://x.test", "element", headingItem), ""))
		require.NoError(t, err)
		return out
	}

	foreign, unknown := resolve("theirs"), resolve("guessed")

	require.Equal(t, strings.ReplaceAll(foreign, "theirs", "X"), strings.ReplaceAll(unknown, "guessed", "X"))
	require.Contains(t, foreign, workbench.ErrUnknownTab.Error())
	require.Contains(t, foreign, `h2 "Order summary"`)
	require.Empty(t, access.calls)
}

func TestBrowserResolve_AccessErrorsPropagate(t *testing.T) {
	access := &fakeBrowser{err: workbench.ErrNoDesktop}

	_, err := callBrowser(access, "browser_resolve", resolveArgs(pointerLine("b-1", "u", "element", headingItem), ""))

	require.ErrorIs(t, err, workbench.ErrNoDesktop)
}

func TestBrowserResolve_UnreadableAnswer(t *testing.T) {
	access := &fakeBrowser{tabs: []fakeTab{{id: "b-1", thread: "a"}}, reply: `"nope"`}

	_, err := callBrowser(access, "browser_resolve", resolveArgs(pointerLine("b-1", "u", "element", headingItem), ""))

	require.ErrorContains(t, err, "unreadable answer")
}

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

func TestBrowserResolvedItem_DetailRendering(t *testing.T) {
	const reply = `{"items":[{"found":true,"ref":"e1","matchedBy":"selector","text":"Hello","html":"<h2>Hello</h2>","styles":{"color":"red"}}]}`
	tests := []struct {
		detail string
		want   string
	}{
		{"refs", "found e1 (selector)"},
		{"text", "found e1 (selector)\n  text: Hello"},
		{"html", "found e1 (selector)\n  html: <h2>Hello</h2>"},
		{"styles", "found e1 (selector)\n  styles: {\"color\":\"red\"}"},
	}
	for _, tc := range tests {
		t.Run(tc.detail, func(t *testing.T) {
			access := &fakeBrowser{tabs: []fakeTab{{id: "b-1", thread: "a", url: "https://x.test"}}, reply: reply}

			out, err := callBrowser(access, "browser_resolve", resolveArgs(pointerLine("b-1", "https://x.test", "element", headingItem), tc.detail))

			require.NoError(t, err)
			require.Contains(t, out, tc.want)
			require.Contains(t, access.calls[0].args, `"detail":"`+tc.detail+`"`)
		})
	}
}

func TestBrowserResolvedItem_MatchDefaultsToSelector(t *testing.T) {
	access := &fakeBrowser{
		tabs:  []fakeTab{{id: "b-1", thread: "a", url: "https://x.test"}},
		reply: `{"items":[{"found":true,"ref":"e9"}]}`,
	}

	out, err := callBrowser(access, "browser_resolve", resolveArgs(pointerLine("b-1", "https://x.test", "element", headingItem), ""))

	require.NoError(t, err)
	require.Contains(t, out, "found e9 (selector)")
}
