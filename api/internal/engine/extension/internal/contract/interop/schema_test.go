package interop_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interop/interopport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interop/interoptest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope/scopetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const repoSchema = `{"type":"object","required":["repo"],"properties":{"repo":{"type":"string"}}}`

func schemaDirectory(
	input string,
) interopport.Directory {
	return interoptest.ForgeDirectoryWith([]registry.Function{{
		Name:  "pull-request-for",
		Input: json.RawMessage(input),
	}})
}

func TestInteropCallValidatesPayload(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		args    string
		served  int
		wantErr error
	}{
		{name: "args matching the schema are served", input: repoSchema, args: `{"repo":"a"}`, served: 1},
		{name: "args failing the schema are invalid", input: repoSchema, args: `{"repo":3}`, wantErr: fault.ErrInvalid},
		{name: "a missing required field is invalid", input: repoSchema, args: `{}`, wantErr: fault.ErrInvalid},
		{name: "a function without a schema takes any JSON", args: `{"x":1}`, served: 1},
		{name: "args that are not JSON are invalid", input: repoSchema, args: `{`, wantErr: fault.ErrInvalid},
		{name: "a broken schema fails the call", input: `{"type":`, args: `{}`, wantErr: fault.ErrFailed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			providers := interoptest.NewProviders("", nil)
			c := scopetest.NewContract()
			svc := interop.New(c, schemaDirectory(tt.input), interoptest.Approved(), providers)
			caller := c.Action(scopetest.SampleCall(), domain.UserOrigin())
			request := interop.Request{Consumer: "deploy", Iface: interoptest.Forge, Function: "pull-request-for", Args: tt.args}

			_, err := svc.Call(context.Background(), caller, scope.Chain{}, request)

			requireOutcome(t, err, tt.wantErr, "")
			require.Len(t, providers.Served(), tt.served)
		})
	}
}
