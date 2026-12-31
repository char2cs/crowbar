package pair_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/pair"
	"github.com/char2cs/crowbar/api/internal/app/usecase/pairing"
)

func TestRedeemAnswers(t *testing.T) {
	boom := errors.New("boom")
	tests := []redeemCase{
		{
			name:         "valid code redeems",
			body:         `{"code":"123456","name":"laptop"}`,
			wantStatus:   http.StatusOK,
			wantBody:     `"clientId":"client-1"`,
			wantRedeemed: 1,
		},
		{
			name:         "missing code is a bad request",
			body:         `{"name":"laptop"}`,
			wantStatus:   http.StatusBadRequest,
			wantRedeemed: 0,
		},
		{
			name:         "name longer than 64 is a bad request",
			body:         `{"code":"123456","name":"` + strings.Repeat("n", 65) + `"}`,
			wantStatus:   http.StatusBadRequest,
			wantRedeemed: 0,
		},
		{
			name:         "invalid json is a bad request",
			body:         `{"code":`,
			wantStatus:   http.StatusBadRequest,
			wantRedeemed: 0,
		},
		{
			name:         "oversized body is refused",
			body:         `{"code":"` + strings.Repeat("9", 5000) + `"}`,
			wantStatus:   http.StatusRequestEntityTooLarge,
			wantBody:     "pairing request is too large",
			wantRedeemed: 0,
		},
		{
			name:         "unknown code is unauthorized",
			body:         `{"code":"123456"}`,
			redeemErr:    pairing.ErrBadCode,
			wantStatus:   http.StatusUnauthorized,
			wantBody:     "pairing code is not valid",
			wantRedeemed: 1,
		},
		{
			name:         "expired code is unauthorized",
			body:         `{"code":"123456"}`,
			redeemErr:    pairing.ErrCodeExpired,
			wantStatus:   http.StatusUnauthorized,
			wantBody:     "pairing code is not valid",
			wantRedeemed: 1,
		},
		{
			name:         "no outstanding code is unauthorized",
			body:         `{"code":"123456"}`,
			redeemErr:    pairing.ErrNoCode,
			wantStatus:   http.StatusUnauthorized,
			wantBody:     "pairing code is not valid",
			wantRedeemed: 1,
		},
		{
			name:         "other failures are internal",
			body:         `{"code":"123456"}`,
			redeemErr:    boom,
			wantStatus:   http.StatusInternalServerError,
			wantBody:     "boom",
			wantRedeemed: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkRedeem(t, tt)
		})
	}
}

type redeemCase struct {
	name         string
	body         string
	redeemErr    error
	wantStatus   int
	wantBody     string
	wantRedeemed int
}

func checkRedeem(
	t *testing.T,
	tt redeemCase,
) {
	t.Helper()
	codes := &fakeCodes{token: "token-1", redeemErr: tt.redeemErr}
	engine := newEngine(func(rg *gin.RouterGroup) {
		pair.RegisterOpen(rg, codes, epochNow)
	})

	rec := serve(engine, newRequest(t, http.MethodPost, "/pair", tt.body))

	require.Equal(t, tt.wantStatus, rec.Code)
	require.Contains(t, rec.Body.String(), tt.wantBody)
	require.Len(t, codes.redeemed, tt.wantRedeemed)
}

func TestRedeemPassesCodeNameAndTheKeyThatIsHeld(t *testing.T) {
	codes := &fakeCodes{token: "token-1"}
	engine := newEngine(func(rg *gin.RouterGroup) {
		pair.RegisterOpen(rg, codes, epochNow)
	})

	request := newRequest(t, http.MethodPost, "/pair", `{"code":"654321","name":"phone"}`)
	request.Header.Set("Authorization", "Bearer old-token")
	rec := serve(engine, request)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), `"token":"token-1"`)
	require.Contains(t, rec.Body.String(), `"name":"Studio Mac"`)
	require.Equal(t, []pairing.Request{{Code: "654321", Name: "phone", Held: "old-token"}}, codes.redeemed)
}
