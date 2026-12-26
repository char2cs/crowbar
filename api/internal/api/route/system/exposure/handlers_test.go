package exposure_test

import (
	"crypto/tls"
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPutChangesExposure(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name         string
		body         string
		tlsState     *tls.ConnectionState
		enableErr    error
		disableErr   error
		wantStatus   int
		wantBody     string
		wantDisables int
		wantEnabled  string
	}{
		{
			name:       "tls is refused",
			body:       `{"enabled":false}`,
			tlsState:   &tls.ConnectionState{},
			wantStatus: http.StatusForbidden,
			wantBody:   "device connections can only be changed from this computer",
		},
		{
			name:       "invalid json is a bad request",
			body:       `{"enabled":`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:         "disable succeeds",
			body:         `{"enabled":false}`,
			wantStatus:   http.StatusOK,
			wantBody:     `"enabled":false`,
			wantDisables: 1,
		},
		{
			name:         "disable failure is internal",
			body:         `{"enabled":false}`,
			disableErr:   boom,
			wantStatus:   http.StatusInternalServerError,
			wantBody:     "boom",
			wantDisables: 1,
		},
		{
			name:        "enable succeeds with the address",
			body:        `{"enabled":true,"address":"0.0.0.0:7777"}`,
			wantStatus:  http.StatusOK,
			wantBody:    `"address":"0.0.0.0:7777"`,
			wantEnabled: "0.0.0.0:7777",
		},
		{
			name:        "enable failure is a bad request",
			body:        `{"enabled":true,"address":"x"}`,
			enableErr:   boom,
			wantStatus:  http.StatusBadRequest,
			wantBody:    "boom",
			wantEnabled: "x",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			access := &fakeAccess{enableErr: tt.enableErr, disableErr: tt.disableErr}
			req := newRequest(t, http.MethodPut, tt.body)
			req.TLS = tt.tlsState

			rec := serve(newEngine(access), req)

			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
			require.Equal(t, tt.wantDisables, access.disables)
			require.Equal(t, tt.wantEnabled, access.enabledTo)
		})
	}
}
