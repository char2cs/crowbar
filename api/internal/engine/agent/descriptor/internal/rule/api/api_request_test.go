package api_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/api"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/event"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/wire"
)

func TestAPITransport_EventRequestReferencesMustExist(t *testing.T) {
	d := withHTTP(valid())
	d.Events["permission"] = event.Spec{Ask: wire.Ref{"approval"}, ReplyRequest: "answer"}
	err := rule.Apply(d)
	require.ErrorIs(t, err, text.ErrInvalidDescriptor)
	assert.Contains(t, err.Error(), "reply_request")

	d.Runtime.API.Requests["answer"] = api.RequestSpec{Method: "POST", Path: "/runs/{run_id}/answer"}
	require.NoError(t, rule.Apply(d))

	d.Events["user_prompt"] = event.Spec{Out: wire.Ref{"send"}, Transport: "api", Fresh: []payload.CallStep{{Call: "missing"}}}
	err = rule.Apply(d)
	require.ErrorIs(t, err, text.ErrInvalidDescriptor)
	assert.Contains(t, err.Error(), "missing")
}

func TestAPITransport_RequestPlaceholdersComeFromStepsAndReplies(t *testing.T) {
	d := withHTTP(valid())
	d.Events["user_prompt"] = event.Spec{
		Out: wire.Ref{"send"}, Transport: "api",
		Action: []payload.CallStep{{Call: "say", Send: map[string]any{"text": "{text}"}}},
	}
	d.Runtime.API.Requests["say"] = api.RequestSpec{Method: "POST", Path: "/runs/{run_id}/say", Body: map[string]any{"t": "{text}"}}
	require.NoError(t, rule.Apply(d))

	d.Events["permission"] = event.Spec{Ask: wire.Ref{"approval"}, ReplyRequest: "answer"}
	d.Runtime.API.Requests["answer"] = api.RequestSpec{
		Method: "POST", Path: "/answers/{ask_id}", Body: map[string]any{"decision": "{decision}"},
	}
	require.NoError(t, rule.Apply(d))

	d.Runtime.API.Requests["say"].Body["u"] = "{nowhere}"
	require.ErrorContains(t, rule.Apply(d), "{nowhere}")
}
