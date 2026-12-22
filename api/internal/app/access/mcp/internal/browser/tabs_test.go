package browser_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBrowserTabs_DefaultsToTheOnlyTab(t *testing.T) {
	tests := []struct {
		name string
		tabs []fakeTab
	}{
		{name: "the only tab", tabs: []fakeTab{{id: "t1", thread: "a"}}},
		{name: "other threads tabs do not count", tabs: []fakeTab{{id: "t1", thread: "a"}, {id: "t2", thread: "b"}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			access := &fakeBrowser{tabs: tc.tabs, reply: `"ok"`}

			_, err := callBrowser(access, "browser_snapshot", `{}`)

			require.NoError(t, err)
			require.Equal(t, "t1", access.calls[0].tab)
		})
	}
}

func TestBrowserTabs_RefusesToGuess(t *testing.T) {
	tests := []struct {
		name string
		tabs []fakeTab
		want string
	}{
		{name: "no tab", want: "browser_open"},
		{name: "several tabs", tabs: []fakeTab{{id: "t1", thread: "a"}, {id: "t2", thread: "a"}}, want: "pass tab"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			access := &fakeBrowser{tabs: tc.tabs, reply: `"ok"`}

			_, err := callBrowser(access, "browser_snapshot", `{}`)

			require.ErrorContains(t, err, tc.want)
			require.Empty(t, access.calls)
		})
	}
}
