package exposure_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	coreexposure "github.com/char2cs/crowbar/api/internal/core/exposure"
)

type exposureBody struct {
	Data struct {
		Enabled     bool     `json:"enabled"`
		Address     string   `json:"address"`
		Reachable   []string `json:"reachable"`
		Fingerprint string   `json:"fingerprint"`
		Error       string   `json:"error"`
	} `json:"data"`
}

func TestGetReportsTheExposureStatus(t *testing.T) {
	tests := []struct {
		name          string
		status        coreexposure.Status
		wantReachable []string
	}{
		{
			name:          "nil reachable is an empty list",
			status:        coreexposure.Status{Enabled: false},
			wantReachable: []string{},
		},
		{
			name: "reachable addresses are kept",
			status: coreexposure.Status{
				Enabled:     true,
				Address:     "0.0.0.0:7777",
				Reachable:   []string{"192.168.1.2:7777"},
				Fingerprint: "ab:cd",
				Error:       "bind failed",
			},
			wantReachable: []string{"192.168.1.2:7777"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(newEngine(&fakeAccess{st: tt.status}), newRequest(t, http.MethodGet, ""))

			require.Equal(t, http.StatusOK, rec.Code)
			var env exposureBody
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &env))
			require.Equal(t, tt.status.Enabled, env.Data.Enabled)
			require.Equal(t, tt.status.Address, env.Data.Address)
			require.Equal(t, tt.wantReachable, env.Data.Reachable)
			require.Equal(t, tt.status.Fingerprint, env.Data.Fingerprint)
			require.Equal(t, tt.status.Error, env.Data.Error)
		})
	}
}
