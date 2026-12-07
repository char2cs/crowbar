package pair_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/pair"
	"github.com/char2cs/crowbar/api/internal/app/usecase/pairing"
	coreexposure "github.com/char2cs/crowbar/api/internal/core/exposure"
	domainclient "github.com/char2cs/crowbar/api/internal/domain/client"
)

type redeemCall struct {
	code string
	name string
}

type fakeCodes struct {
	minted    string
	mintErr   error
	token     string
	redeemErr error
	redeemed  []redeemCall
}

func (f *fakeCodes) Mint(
	_ time.Time,
) (
	string,
	error,
) {
	return f.minted, f.mintErr
}

func (f *fakeCodes) Redeem(
	_ context.Context,
	code string,
	name string,
	_ time.Time,
) (
	string,
	domainclient.Client,
	error,
) {
	f.redeemed = append(f.redeemed, redeemCall{code: code, name: name})
	if f.redeemErr != nil {
		return "", domainclient.Client{}, f.redeemErr
	}
	return f.token, domainclient.Client{ID: "client-1"}, nil
}

type fakeAccess struct {
	st coreexposure.Status
}

func (f fakeAccess) Status() coreexposure.Status {
	return f.st
}

type clock struct {
	now time.Time
}

func (c *clock) Now() time.Time {
	return c.now
}

func newEngine(
	register func(rg *gin.RouterGroup),
) *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	register(engine.Group("/v1"))
	return engine
}

func newRequest(
	t *testing.T,
	method string,
	path string,
	body string,
) *http.Request {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, "/v1"+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = "192.0.2.1:4000"
	return req
}

func serve(
	engine *gin.Engine,
	req *http.Request,
) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

type step struct {
	remote  string
	advance time.Duration
	want    int
}

func runRedeemSteps(
	t *testing.T,
	steps []step,
) {
	t.Helper()
	clk := &clock{now: epochNow()}
	engine := newEngine(func(rg *gin.RouterGroup) {
		pair.RegisterOpen(rg, &fakeCodes{redeemErr: pairing.ErrBadCode}, clk.Now)
	})
	for i, s := range steps {
		clk.now = clk.now.Add(s.advance)
		req := newRequest(t, http.MethodPost, "/pair", `{"code":"123456"}`)
		req.RemoteAddr = s.remote
		rec := serve(engine, req)
		require.Equal(t, s.want, rec.Code, "request %d", i)
	}
}

func TestRegisterMountsEachRouteOnItsOwnGroup(t *testing.T) {
	tests := []struct {
		name       string
		register   func(rg *gin.RouterGroup)
		method     string
		path       string
		wantStatus int
	}{
		{
			name: "open group serves redeem",
			register: func(rg *gin.RouterGroup) {
				pair.RegisterOpen(rg, &fakeCodes{redeemErr: pairing.ErrBadCode}, epochNow)
			},
			method:     http.MethodPost,
			path:       "/pair",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name: "open group does not serve mint",
			register: func(rg *gin.RouterGroup) {
				pair.RegisterOpen(rg, &fakeCodes{}, epochNow)
			},
			method:     http.MethodPost,
			path:       "/pair/code",
			wantStatus: http.StatusNotFound,
		},
		{
			name: "guarded group serves mint",
			register: func(rg *gin.RouterGroup) {
				pair.RegisterGuarded(rg, &fakeCodes{minted: "123456"}, fakeAccess{st: coreexposure.Status{Enabled: true}}, epochNow)
			},
			method:     http.MethodPost,
			path:       "/pair/code",
			wantStatus: http.StatusOK,
		},
		{
			name: "guarded group does not serve redeem",
			register: func(rg *gin.RouterGroup) {
				pair.RegisterGuarded(rg, &fakeCodes{}, fakeAccess{}, epochNow)
			},
			method:     http.MethodPost,
			path:       "/pair",
			wantStatus: http.StatusNotFound,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkMounts(t, tt.register, tt.method, tt.path, tt.wantStatus)
		})
	}
}

func checkMounts(
	t *testing.T,
	register func(rg *gin.RouterGroup),
	method string,
	path string,
	wantStatus int,
) {
	t.Helper()
	engine := newEngine(register)
	rec := serve(engine, newRequest(t, method, path, `{"code":"123456"}`))
	require.Equal(t, wantStatus, rec.Code)
}

func epochNow() time.Time {
	return time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
}
