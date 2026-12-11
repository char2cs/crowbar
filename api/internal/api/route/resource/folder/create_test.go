package folder_test

import (
	"context"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/middleware/idempotency"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type memoryStore struct {
	mu      sync.Mutex
	results map[string][]byte
}

func (m *memoryStore) Reserve(
	_ context.Context,
	client string,
	key string,
) (
	idempotency.Outcome,
	error,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	stored, seen := m.results[client+key]
	if !seen {
		m.results[client+key] = nil
		return idempotency.Outcome{State: idempotency.Reserved}, nil
	}
	if stored == nil {
		return idempotency.Outcome{State: idempotency.Pending}, nil
	}
	return idempotency.Outcome{State: idempotency.Completed, Result: stored}, nil
}

func (m *memoryStore) Complete(
	_ context.Context,
	client string,
	key string,
	result []byte,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.results[client+key] = result
	return nil
}

func TestCreateAnswers(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		fake       *fakeEngine
		wantStatus int
		wantBody   string
		wantInput  usecase.CreateInput
	}{
		{
			name:       "create appends to the named parent",
			body:       `{"name":"Docs","parentId":"home"}`,
			fake:       &fakeEngine{},
			wantStatus: http.StatusCreated,
			wantBody:   `"id":"made"`,
			wantInput:  usecase.CreateInput{Space: "s1", Parent: "home", Label: "Docs", Index: math.MaxInt32},
		},
		{
			name:       "create honours the minted id and order",
			body:       `{"id":"f9","name":"Docs","order":2}`,
			fake:       &fakeEngine{},
			wantStatus: http.StatusCreated,
			wantInput:  usecase.CreateInput{Space: "s1", ID: "f9", Label: "Docs", Index: 2},
		},
		{
			name:       "malformed body is refused",
			body:       `{`,
			fake:       &fakeEngine{},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "refusal surfaces its problem code",
			body:       `{"name":"Docs"}`,
			fake:       &fakeEngine{createErr: problem.New(problem.TreeNotAContainer, "That row can't hold this one")},
			wantStatus: http.StatusConflict,
			wantBody:   "tree_not_a_container",
			wantInput:  usecase.CreateInput{Space: "s1", Label: "Docs", Index: math.MaxInt32},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, newEngine(t, tt.fake), http.MethodPost, "/spaces/s1/folders", tt.body)
			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
			require.Equal(t, tt.wantInput, tt.fake.created)
		})
	}
}

func TestCreateRunsOnceUnderARepeatedIdempotencyKey(t *testing.T) {
	fake := &fakeEngine{}
	guard := idempotency.New(&memoryStore{results: map[string][]byte{}}, localClient)
	engine := newEngine(t, fake, guard.Handler())

	first := sendKeyed(t, engine)
	second := sendKeyed(t, engine)

	require.Equal(t, http.StatusCreated, first.Code)
	require.Equal(t, first.Code, second.Code)
	require.JSONEq(t, first.Body.String(), second.Body.String())
	require.Equal(t, 1, fake.creates)
}

func localClient(
	_ context.Context,
) (
	client string,
	ok bool,
) {
	return "client-1", true
}

func sendKeyed(
	t *testing.T,
	engine *gin.Engine,
) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/spaces/s1/folders", strings.NewReader(`{"name":"Docs"}`))
	req.Header.Set(idempotency.Header, "key-1")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}
