package ext_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/extui"
)

func TestActionOriginComesFromTheBodyAsCallerKind(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
		want       extui.Caller
	}{
		{name: "page names its own extension", body: `{"id":"a","origin":"page"}`, wantStatus: http.StatusOK, want: extui.Caller{Kind: extui.CallerPage, Page: "git"}},
		{name: "user is direct", body: `{"id":"a","origin":"user"}`, wantStatus: http.StatusOK, want: extui.Caller{Kind: extui.CallerDirect}},
		{name: "agent is refused", body: `{"id":"a","origin":"agent"}`, wantStatus: http.StatusBadRequest},
		{name: "page cannot name another extension", body: `{"id":"a","origin":"page","page":"other"}`, wantStatus: http.StatusOK, want: extui.Caller{Kind: extui.CallerPage, Page: "git"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newHarness(t)
			rec := h.send(t, http.MethodPost, "/ext/git/action", tt.body)
			require.Equal(t, tt.wantStatus, rec.Code)
			require.Equal(t, tt.want, h.actions.got.Caller)
		})
	}
}

func TestActionValuesAreOptional(t *testing.T) {
	h := newHarness(t)
	rec := h.send(t, http.MethodPost, "/ext/git/action", `{"id":"a","origin":"user"}`)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Empty(t, h.actions.got.Values)
}
