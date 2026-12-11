package permission_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/middleware/auth"
)

func TestDecisionsRecordTheApprovingClient(t *testing.T) {
	tests := []struct {
		name   string
		paired *auth.PairedClient
		want   string
	}{
		{name: "local socket is the local client", want: "local"},
		{name: "paired app is its client id", paired: &auth.PairedClient{ID: "c-1", Name: "phone"}, want: "c-1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig()
			r.paired = tt.paired

			r.serve(t, http.MethodPost, "/permissions", `{"extension":"git","grant":"process:git"}`)
			r.serve(t, http.MethodDelete, "/permissions/git:process:git", "")

			require.Equal(t, tt.want, r.approvals.approved[0].client)
			require.Equal(t, tt.want, r.approvals.revoked[0].client)
		})
	}
}
