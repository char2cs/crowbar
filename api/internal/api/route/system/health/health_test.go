package health_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/system/health"
	"github.com/char2cs/crowbar/api/internal/core/metadata"
)

const (
	healthPath      = "/v1/health"
	bootgateFixture = "../../../../core/bootgate/testdata/health-ok.json"
	fixturePID      = "4242"
	fixtureVersion  = "0.1.0"
	deadLetterCount = 3
)

type fakeDeadLetters struct {
	count int
	err   error
}

func (f fakeDeadLetters) DeadLetterCount(
	_ context.Context,
) (
	count int,
	err error,
) {
	return f.count, f.err
}

type envelope struct {
	Success bool   `json:"success"`
	Error   string `json:"error"`
	Data    struct {
		Status          string `json:"status"`
		Version         string `json:"version"`
		PID             int    `json:"pid"`
		ChatDeadLetters *int   `json:"chatDeadLetters"`
	} `json:"data"`
}

func serve(
	t *testing.T,
	deadLetters health.DeadLetters,
) *httptest.ResponseRecorder {
	t.Helper()

	gin.SetMode(gin.TestMode)
	r := gin.New()
	health.Register(r.Group("/v1"), deadLetters)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, healthPath, nil))
	return rec
}

func TestRegister_ReportsStatusVersionPIDAndDeadLetters(t *testing.T) {
	counted := deadLetterCount
	tests := []struct {
		name      string
		counter   fakeDeadLetters
		wantCount *int
	}{
		{name: "counted", counter: fakeDeadLetters{count: deadLetterCount}, wantCount: &counted},
		{name: "unknown count is omitted", counter: fakeDeadLetters{err: errors.New("ledger closed")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, tt.counter)

			require.Equal(t, http.StatusOK, rec.Code)
			var body envelope
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
			assert.True(t, body.Success)
			assert.Empty(t, body.Error)
			assert.Equal(t, "ok", body.Data.Status)
			assert.NotEmpty(t, body.Data.Version)
			assert.Equal(t, os.Getpid(), body.Data.PID)
			assert.Equal(t, tt.wantCount, body.Data.ChatDeadLetters)
		})
	}
}

func TestRegister_MatchesTheDesktopFixture(t *testing.T) {
	want, err := os.ReadFile(filepath.Clean(bootgateFixture))
	require.NoError(t, err)

	rec := serve(t, fakeDeadLetters{})

	body := strings.Replace(rec.Body.String(), `"pid":`+strconv.Itoa(os.Getpid()), `"pid":`+fixturePID, 1)
	body = strings.Replace(body, `"version":"`+metadata.GetVersion()+`"`, `"version":"`+fixtureVersion+`"`, 1)
	assert.Equal(t, string(want), body)
}
