package contract_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
)

func TestInteropAdmits(t *testing.T) {
	broken := errors.New("store down")
	needs := verdict.Denied{Denial: verdict.NeedsApproval{Grant: "use:" + forge}}
	tests := []struct {
		name       string
		directory  fakeDirectory
		subscriber extension.ID
		event      string
		verdict    error
		want       bool
		wantErr    error
	}{
		{name: "holder receives the event", directory: forgeDirectory(), subscriber: "deploy", event: "forge.pr-changed", want: true},
		{name: "unapproved grant is acked as denied", directory: forgeDirectory(), subscriber: "deploy", event: "forge.pr-changed", verdict: needs},
		{name: "non-user of the interface gets nothing", directory: forgeDirectory(), subscriber: "stranger", event: "forge.pr-changed"},
		{name: "unknown event reaches no one", directory: forgeDirectory(), subscriber: "deploy", event: "git.other"},
		{name: "provider off delivers nothing", directory: offDirectory(), subscriber: "deploy", event: "forge.pr-changed"},
		{name: "store failure surfaces", directory: forgeDirectory(), subscriber: "deploy", event: "forge.pr-changed", verdict: broken, wantErr: broken},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			grants := fakeGrants{verdicts: map[string]error{"use:" + forge: tt.verdict}}
			interop := contract.NewInterop(newContract(), tt.directory, grants, &fakeProviders{})

			got, err := interop.Admits(context.Background(), tt.subscriber, tt.event)

			require.ErrorIs(t, err, tt.wantErr)
			require.Equal(t, tt.want, got)
		})
	}
}
