package mcp_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/mcp"
	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/caller"
)

type coreTabs struct{}

func (coreTabs) Tabs(
	string,
) json.RawMessage {
	return json.RawMessage("tabs")
}

func (coreTabs) Do(
	context.Context,
	string,
	string,
	string,
	json.RawMessage,
) (
	json.RawMessage,
	error,
) {
	return nil, errors.New("not driven here")
}

func TestCoreTools_Call_RoutesBetweenBrowserAndCoreTools(t *testing.T) {
	tools := mcp.NewCoreTools(coreTabs{}, nil, nil, nil, nil)
	cases := []struct {
		name    string
		tool    string
		want    string
		wantErr bool
	}{
		{name: "a browser tool is served by the browser", tool: "browser_tabs", want: "tabs"},
		{name: "any other tool goes to core, which refuses an unknown one", tool: "nonsense", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			text, _, err := tools.Call(t.Context(), caller.Caller{ThreadID: "t1"}, tc.tool, nil)

			require.Equal(t, tc.wantErr, err != nil)
			require.Equal(t, tc.want, text)
		})
	}
}
