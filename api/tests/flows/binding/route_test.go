package binding_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
)

func TestRoute_FieldsRenamePayload(t *testing.T) {
	tests := []struct {
		name   string
		fields map[string]string
		want   string
	}{
		{name: "renamed", fields: map[string]string{"text": "body"}, want: `{"body":"hi"}`},
		{name: "unlisted argument keeps its name", fields: map[string]string{"other": "x"}, want: `{"text":"hi"}`},
		{name: "no fields", want: `{"text":"hi"}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			route := binding.Route{Method: "POST", Path: "/v1/send", Fields: tc.fields}
			tables := map[daemon.APIVersion]binding.Table{daemon.V1: {"thread.send": route}}
			got, err := binding.New(tables).Resolve(daemon.V1, "thread.send", map[string]any{"text": "hi"})
			require.NoError(t, err)
			require.JSONEq(t, tc.want, string(got.Body))
		})
	}
}
