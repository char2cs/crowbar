package rule_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func TestAPITransport_EventRequestReferencesMustExist(t *testing.T) {
	d := withHTTP(valid())
	d.Events["permission"] = spec.EventSpec{Ask: spec.WireRef{"approval"}, ReplyRequest: "answer"}
	err := rule.Apply(d)
	require.ErrorIs(t, err, rule.ErrInvalidDescriptor)
	assert.Contains(t, err.Error(), "reply_request")

	d.Runtime.API.Requests["answer"] = spec.RequestSpec{Method: "POST", Path: "/runs/{run_id}/answer"}
	require.NoError(t, rule.Apply(d))

	d.Events["user_prompt"] = spec.EventSpec{Out: spec.WireRef{"send"}, Transport: "api", Fresh: []spec.CallStep{{Call: "missing"}}}
	err = rule.Apply(d)
	require.ErrorIs(t, err, rule.ErrInvalidDescriptor)
	assert.Contains(t, err.Error(), "missing")
}

func TestAPITransport_RequestPlaceholdersComeFromStepsAndReplies(t *testing.T) {
	d := withHTTP(valid())
	d.Events["user_prompt"] = spec.EventSpec{
		Out: spec.WireRef{"send"}, Transport: "api",
		Action: []spec.CallStep{{Call: "say", Send: map[string]any{"text": "{text}"}}},
	}
	d.Runtime.API.Requests["say"] = spec.RequestSpec{Method: "POST", Path: "/runs/{run_id}/say", Body: map[string]any{"t": "{text}"}}
	require.NoError(t, rule.Apply(d))

	d.Events["permission"] = spec.EventSpec{Ask: spec.WireRef{"approval"}, ReplyRequest: "answer"}
	d.Runtime.API.Requests["answer"] = spec.RequestSpec{
		Method: "POST", Path: "/answers/{ask_id}", Body: map[string]any{"decision": "{decision}"},
	}
	require.NoError(t, rule.Apply(d))

	d.Runtime.API.Requests["say"].Body["u"] = "{nowhere}"
	require.ErrorContains(t, rule.Apply(d), "{nowhere}")
}
