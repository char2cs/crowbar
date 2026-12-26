package process

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
)

func granting(
	request binding.Request,
) string {
	switch request.Path {
	case permissionsPath:
		return pendingGrants(request)
	case extensionsPath:
		return `{"extensions":[{"id":"git","desired":"disabled"},{"id":"a","desired":"disabled"},{"id":"b","desired":"enabled"}]}`
	}
	return `{}`
}

func pendingGrants(
	request binding.Request,
) string {
	if request.Body != nil {
		return `{}`
	}
	return `[{"extension":"a","capability":"mcp","state":"needs-approval"},{"extension":"a","capability":"net","state":"approved"}]`
}

func TestEnableAllApprovesAndEnablesEveryAddedExtension(t *testing.T) {
	open := &fakeSession{answer: granting}
	require.NoError(t, enableAll(context.Background(), open))
	require.Equal(t, []string{
		"GET /v1/permissions",
		`POST /v1/permissions {"extension":"a","grant":"mcp"}`,
		"GET /v1/extensions",
		"POST /v1/extensions/a/enable",
	}, open.asked)
}
