package pair_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/pair"
	coreexposure "github.com/char2cs/crowbar/api/internal/core/exposure"
)

func TestMintAnswers(t *testing.T) {
	boom := errors.New("boom")
	reachable := []string{"10.0.0.2:7777"}
	tests := []mintCase{
		{
			name:       "device connections off is a conflict",
			status:     coreexposure.Status{Enabled: false},
			wantStatus: http.StatusConflict,
			wantBody:   []string{"device connections are off"},
		},
		{
			name:       "enabled host mints a code with its fingerprint and addresses",
			status:     coreexposure.Status{Enabled: true, Fingerprint: "fp-1", Digest: "d1", Reachable: reachable},
			wantStatus: http.StatusOK,
			wantBody: []string{
				`"code":"123456"`,
				`"serverFingerprint":"fp-1"`,
				`"addresses":["10.0.0.2:7777"]`,
				`"expiresAt":"2026-01-02T03:09:05Z"`,
				`"name":"Studio Mac"`,
				`"link":"123456 d1 10.0.0.2:7777"`,
				`"picture":["10","01"]`,
			},
		},
		{
			name:        "a picture that can't be made still gives the code, as an older daemon would",
			status:      coreexposure.Status{Enabled: true},
			describeErr: boom,
			wantStatus:  http.StatusOK,
			wantBody:    []string{`"code":"123456"`},
			wantNot:     []string{`"picture"`, `"link"`},
		},
		{
			name:       "mint failure is internal",
			status:     coreexposure.Status{Enabled: true},
			mintErr:    boom,
			wantStatus: http.StatusInternalServerError,
			wantBody:   []string{"boom"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkMint(t, tt)
		})
	}
}

type mintCase struct {
	name        string
	status      coreexposure.Status
	mintErr     error
	describeErr error
	wantStatus  int
	wantBody    []string
	wantNot     []string
}

func checkMint(
	t *testing.T,
	tt mintCase,
) {
	t.Helper()
	codes := &fakeCodes{minted: "123456", mintErr: tt.mintErr, describeErr: tt.describeErr}
	engine := newEngine(func(rg *gin.RouterGroup) {
		pair.RegisterGuarded(rg, codes, fakeAccess{st: tt.status}, epochNow)
	})

	rec := serve(engine, newRequest(t, http.MethodPost, "/pair/code", ""))

	require.Equal(t, tt.wantStatus, rec.Code)
	for _, want := range tt.wantBody {
		require.Contains(t, rec.Body.String(), want)
	}
	for _, unwanted := range tt.wantNot {
		require.NotContains(t, rec.Body.String(), unwanted)
	}
}
