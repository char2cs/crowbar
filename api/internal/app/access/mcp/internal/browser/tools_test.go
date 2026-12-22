package browser_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/browser"
	internalcaller "github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/caller"
	enginemcp "github.com/char2cs/crowbar/api/internal/engine/mcp"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/browser"
)

type fakeTab struct {
	id     string
	thread string
	url    string
}

type fakeCall struct {
	thread string
	op     string
	tab    string
	args   string
}

type fakeBrowser struct {
	tabs  []fakeTab
	reply string
	err   error
	calls []fakeCall
}

func (f *fakeBrowser) Do(
	_ context.Context,
	threadID string,
	op string,
	tabID string,
	args json.RawMessage,
) (
	json.RawMessage,
	error,
) {
	if f.err != nil {
		return nil, f.err
	}
	if tabID != "" && !f.owns(threadID, tabID) {
		return nil, workbench.ErrUnknownTab
	}
	f.calls = append(f.calls, fakeCall{thread: threadID, op: op, tab: tabID, args: string(args)})
	return json.RawMessage(f.reply), nil
}

func (f *fakeBrowser) Tabs(
	threadID string,
) json.RawMessage {
	list := []map[string]string{}
	for _, tab := range f.tabs {
		if tab.thread == threadID {
			list = append(list, map[string]string{"id": tab.id, "url": tab.url})
		}
	}
	raw, _ := json.Marshal(list)
	return raw
}

func (f *fakeBrowser) owns(
	threadID string,
	tabID string,
) bool {
	for _, tab := range f.tabs {
		if tab.id == tabID && tab.thread == threadID {
			return true
		}
	}
	return false
}

func callBrowserImages(
	access *fakeBrowser,
	name string,
	args string,
) (
	string,
	[]enginemcp.Image,
	error,
) {
	caller := internalcaller.Caller{ThreadID: "a"}
	return browser.New(access).Call(context.Background(), caller, name, json.RawMessage(args))
}

func callBrowser(
	access *fakeBrowser,
	name string,
	args string,
) (
	string,
	error,
) {
	text, _, err := callBrowserImages(access, name, args)
	return text, err
}

func TestBrowserTools_Call(t *testing.T) {
	one := []fakeTab{{id: "t1", thread: "a"}}
	tests := []struct {
		name     string
		tabs     []fakeTab
		reply    string
		tool     string
		args     string
		wantText string
		wantCall fakeCall
	}{
		{
			name: "open needs no tab and forwards its arguments", reply: `{"tab":"t1"}`,
			tool: "browser_open", args: `{"url":"https://example.com"}`,
			wantText: `{"tab":"t1"}`,
			wantCall: fakeCall{thread: "a", op: "open", args: `{"url":"https://example.com"}`},
		},
		{
			name: "string results are unquoted", tabs: one, reply: `"page text"`,
			tool: "browser_snapshot", args: `{}`,
			wantText: "page text",
			wantCall: fakeCall{thread: "a", op: "snapshot", tab: "t1", args: `{}`},
		},
		{
			name: "an empty result is ok", tabs: one, reply: ``,
			tool: "browser_back", args: `{}`,
			wantText: "ok",
			wantCall: fakeCall{thread: "a", op: "back", tab: "t1", args: `{}`},
		},
		{
			name: "the named tab is used and not forwarded", tabs: []fakeTab{{id: "t1", thread: "a"}, {id: "t2", thread: "a"}}, reply: `"x"`,
			tool: "browser_click", args: `{"tab":"t2","ref":"e1"}`,
			wantText: "x",
			wantCall: fakeCall{thread: "a", op: "click", tab: "t2", args: `{"ref":"e1"}`},
		},
		{
			name: "null arguments are an empty object", tabs: one, reply: `"x"`,
			tool: "browser_reload", args: `null`,
			wantText: "x",
			wantCall: fakeCall{thread: "a", op: "reload", tab: "t1", args: `{}`},
		},
		{
			name: "press_key keeps its underscore as the op", tabs: one, reply: `"x"`,
			tool: "browser_press_key", args: `{"key":"Enter"}`,
			wantText: "x",
			wantCall: fakeCall{thread: "a", op: "press_key", tab: "t1", args: `{"key":"Enter"}`},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			access := &fakeBrowser{tabs: tc.tabs, reply: tc.reply}

			text, err := callBrowser(access, tc.tool, tc.args)

			require.NoError(t, err)
			require.Equal(t, tc.wantText, text)
			require.Equal(t, []fakeCall{tc.wantCall}, access.calls)
		})
	}
}

func TestBrowserTools_CallTabsListsOnlyTheCallersTabs(t *testing.T) {
	access := &fakeBrowser{tabs: []fakeTab{{id: "mine", thread: "a"}, {id: "theirs", thread: "b"}}}

	text, err := callBrowser(access, "browser_tabs", `{}`)

	require.NoError(t, err)
	require.Contains(t, text, `"mine"`)
	require.NotContains(t, text, "theirs")
}

func TestBrowserTools_CallRefusesForeignTabs(t *testing.T) {
	tests := []struct {
		tool string
		args string
	}{
		{"browser_navigate", `{"tab":"theirs","url":"https://evil.test"}`},
		{"browser_eval", `{"tab":"theirs","js":"return document.cookie"}`},
		{"browser_snapshot", `{"tab":"theirs"}`},
		{"browser_screenshot", `{"tab":"theirs"}`},
		{"browser_close", `{"tab":"theirs"}`},
		{"browser_eval", `{"tab":"guessed","js":"return 1"}`},
	}
	for _, tc := range tests {
		t.Run(tc.tool+tc.args, func(t *testing.T) {
			access := &fakeBrowser{tabs: []fakeTab{{id: "mine", thread: "a"}, {id: "theirs", thread: "b"}}}

			_, err := callBrowser(access, tc.tool, tc.args)

			require.ErrorIs(t, err, workbench.ErrUnknownTab)
			require.Empty(t, access.calls)
		})
	}
}

func TestBrowserTools_CallUnknownTool(t *testing.T) {
	_, err := callBrowser(&fakeBrowser{}, "set_chat_title", `{}`)

	require.ErrorIs(t, err, browser.ErrNotBrowserTool)
}

func TestBrowserTools_CallWrapsAccessErrors(t *testing.T) {
	access := &fakeBrowser{err: workbench.ErrNoDesktop}

	_, err := callBrowser(access, "browser_open", `{}`)

	require.ErrorIs(t, err, workbench.ErrNoDesktop)
	require.ErrorContains(t, err, "browser_open")
}

func TestBrowserWait_TimeoutIsBounded(t *testing.T) {
	tests := []struct {
		name string
		args string
		want string
	}{
		{"over the maximum", `{"condition":"load","timeoutMs":9999999}`, `{"condition":"load","timeoutMs":30000}`},
		{"absent", `{"condition":"load"}`, `{"condition":"load","timeoutMs":10000}`},
		{"not positive", `{"condition":"load","timeoutMs":-5}`, `{"condition":"load","timeoutMs":10000}`},
		{"not a number", `{"condition":"load","timeoutMs":"soon"}`, `{"condition":"load","timeoutMs":10000}`},
		{"within bounds", `{"condition":"text","value":"hi","timeoutMs":2500}`, `{"condition":"text","timeoutMs":2500,"value":"hi"}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			access := &fakeBrowser{tabs: []fakeTab{{id: "t1", thread: "a"}}, reply: `"ok"`}

			_, err := callBrowser(access, "browser_wait", tc.args)

			require.NoError(t, err)
			require.JSONEq(t, tc.want, access.calls[0].args)
		})
	}
}
