package permission_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/middleware/paired"
	"github.com/char2cs/crowbar/api/internal/api/route/resource/permission"
	"github.com/char2cs/crowbar/api/internal/app/model/settingsview"
)

type decision struct {
	id     string
	client string
}

type fakeApprovals struct {
	views    []settingsview.GrantView
	err      error
	approved []decision
	revoked  []decision
}

func (f *fakeApprovals) List(
	_ context.Context,
) (
	[]settingsview.GrantView,
	error,
) {
	return f.views, f.err
}

func (f *fakeApprovals) Approve(
	_ context.Context,
	grantID string,
	client string,
) error {
	f.approved = append(f.approved, decision{id: grantID, client: client})
	return f.err
}

func (f *fakeApprovals) Revoke(
	_ context.Context,
	grantID string,
	client string,
) error {
	f.revoked = append(f.revoked, decision{id: grantID, client: client})
	return f.err
}

type rig struct {
	approvals *fakeApprovals
	paired    *paired.Client
}

func newRig() *rig {
	return &rig{approvals: &fakeApprovals{}}
}

func (r *rig) serve(
	t *testing.T,
	method string,
	path string,
	body string,
) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	group := engine.Group("/v1")
	group.Use(func(c *gin.Context) {
		if r.paired != nil {
			c.Request = c.Request.WithContext(paired.With(c.Request.Context(), *r.paired))
		}
		c.Next()
	})
	permission.Register(group, r.approvals)
	req := httptest.NewRequestWithContext(t.Context(), method, "/v1"+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

func TestRegisterMountsEveryRoute(t *testing.T) {
	tests := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/permissions"},
		{http.MethodPost, "/permissions"},
		{http.MethodDelete, "/permissions/git:process:git"},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			rec := newRig().serve(t, tt.method, tt.path, `{"extension":"git","grant":"process:git"}`)

			require.NotEqual(t, http.StatusNotFound, rec.Code)
			require.NotEqual(t, http.StatusMethodNotAllowed, rec.Code)
		})
	}
}

func TestDecisionsRecordTheApprovingClient(t *testing.T) {
	tests := []struct {
		name   string
		paired *paired.Client
		want   string
	}{
		{name: "local socket is the local client", want: "local"},
		{name: "paired app is its client id", paired: &paired.Client{ID: "c-1", Name: "phone"}, want: "c-1"},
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
