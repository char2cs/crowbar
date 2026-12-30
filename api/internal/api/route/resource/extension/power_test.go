package extension_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/middleware/paired"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestPowerVerbsAnswer(t *testing.T) {
	tests := []struct {
		name       string
		verb       string
		err        error
		wantStatus int
		wantBody   string
		called     func(*fakePower) []string
	}{
		{
			name:       "enable answers at once",
			verb:       "enable",
			wantStatus: http.StatusOK,
			wantBody:   `"id":"quiver"`,
			called:     func(p *fakePower) []string { return p.enabled },
		},
		{
			name:       "disable answers at once",
			verb:       "disable",
			wantStatus: http.StatusOK,
			wantBody:   `"id":"quiver"`,
			called:     func(p *fakePower) []string { return p.disabled },
		},
		{
			name:       "restart is accepted",
			verb:       "restart",
			wantStatus: http.StatusAccepted,
			wantBody:   `"id":"quiver"`,
			called:     func(p *fakePower) []string { return p.restarted },
		},
		{
			name:       "enable of an unknown id is not found",
			verb:       "enable",
			err:        problem.New(problem.NotFound, "extension not installed"),
			wantStatus: http.StatusNotFound,
			wantBody:   "not installed",
			called:     func(p *fakePower) []string { return p.enabled },
		},
		{
			name:       "restart of an invalid id is invalid",
			verb:       "restart",
			err:        problem.New(problem.InvalidArgument, "bad extension id"),
			wantStatus: http.StatusBadRequest,
			wantBody:   "bad extension id",
			called:     func(p *fakePower) []string { return p.restarted },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig()
			r.power.err = tt.err

			rec := r.serve(t, http.MethodPost, "/extensions/quiver/"+tt.verb, "")

			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
			require.Equal(t, []string{"quiver"}, tt.called(r.power))
		})
	}
}

func TestEnableNamesTheCallingClient(t *testing.T) {
	tests := []struct {
		name   string
		paired *paired.Client
		want   string
	}{
		{name: "the local socket", want: "local"},
		{name: "a paired client", paired: &paired.Client{ID: "phone"}, want: "phone"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig()
			r.paired = tt.paired

			rec := r.serve(t, http.MethodPost, "/extensions/quiver/enable", "")

			require.Equal(t, http.StatusOK, rec.Code)
			require.Equal(t, []string{tt.want}, r.power.clients)
		})
	}
}

func TestEnableTakesWhatThePersonSaw(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantSeen   []string
	}{
		{name: "no body, as the phone sends", wantStatus: http.StatusOK, wantSeen: []string{""}},
		{name: "what the person saw", body: `{"reviewed":"abc"}`, wantStatus: http.StatusOK, wantSeen: []string{"abc"}},
		{name: "a body that is no object", body: `[`, wantStatus: http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig()

			rec := r.serve(t, http.MethodPost, "/extensions/quiver/enable", tt.body)

			require.Equal(t, tt.wantStatus, rec.Code)
			require.Equal(t, tt.wantSeen, r.power.reviewed)
		})
	}
}
