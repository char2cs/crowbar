package thread_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/middleware/idempotency"
	threadprompt "github.com/char2cs/crowbar/api/internal/app/usecase/thread/prompt"
)

func TestPrompt(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		err        error
		wantStatus int
		wantSends  []threadprompt.SendRequest
		wantBody   string
	}{
		{
			name:       "sends the prompt with the selection",
			body:       `{"text":"hi","clientRequestId":"r-1","retryOf":"r-0","provider":"claude","model":"m","effort":"high"}`,
			wantStatus: http.StatusOK,
			wantSends: []threadprompt.SendRequest{{
				Thread: threadID, Text: "hi", RequestID: "r-1", RetryOf: "r-0", Provider: "claude",
				Selection: &threadprompt.SendSelection{Model: "m", Effort: "high"},
			}},
			wantBody: `"runnerId":"runner-1","terminalSessionId":"term-1"`,
		},
		{
			name:       "model alone makes a selection",
			body:       `{"text":"hi","model":"m"}`,
			wantStatus: http.StatusOK,
			wantSends: []threadprompt.SendRequest{{
				Thread: threadID, Text: "hi", Selection: &threadprompt.SendSelection{Model: "m"},
			}},
		},
		{
			name:       "no model or effort sends no selection",
			body:       `{"text":"hi"}`,
			wantStatus: http.StatusOK,
			wantSends:  []threadprompt.SendRequest{{Thread: threadID, Text: "hi"}},
		},
		{name: "malformed body is refused", body: `{`, wantStatus: http.StatusBadRequest},
		{
			name:       "busy thread keeps its code",
			body:       `{"text":"hi"}`,
			err:        errBusy,
			wantStatus: http.StatusConflict,
			wantSends:  []threadprompt.SendRequest{{Thread: threadID, Text: "hi"}},
			wantBody:   `"code":"chat_busy"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runs := &fakeRuns{err: tt.err}

			rec := serve(t, newRunsEngine(t, newFake(), runs), http.MethodPost, "/"+threadID+"/prompts", tt.body)

			require.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			require.Equal(t, tt.wantSends, runs.sends)
			require.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}

type memoryStore struct {
	mu      sync.Mutex
	results map[string][]byte
	started map[string]bool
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
	scope := client + "/" + key
	if result, done := m.results[scope]; done {
		return idempotency.Outcome{State: idempotency.Completed, Result: result}, nil
	}
	if m.started[scope] {
		return idempotency.Outcome{State: idempotency.Pending}, nil
	}
	m.started[scope] = true
	return idempotency.Outcome{State: idempotency.Reserved}, nil
}

func (m *memoryStore) Complete(
	_ context.Context,
	client string,
	key string,
	result []byte,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.results[client+"/"+key] = result
	return nil
}

func localClient(
	_ context.Context,
) (
	client string,
	ok bool,
) {
	return "client-1", true
}

func TestPromptRunsOnceUnderARepeatedIdempotencyKey(t *testing.T) {
	runs := &fakeRuns{}
	guard := idempotency.New(&memoryStore{results: map[string][]byte{}, started: map[string]bool{}}, localClient)
	engine := newRunsEngine(t, newFake(), runs, guard.Handler())
	send := func() *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(
			t.Context(), http.MethodPost, "/v1/spaces/"+spaceID+"/threads/"+threadID+"/prompts", strings.NewReader(`{"text":"hi"}`),
		)
		req.Header.Set(idempotency.Header, "key-1")
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)
		return rec
	}

	first := send()
	second := send()

	require.Equal(t, http.StatusOK, first.Code)
	require.Equal(t, first.Code, second.Code)
	require.JSONEq(t, first.Body.String(), second.Body.String())
	require.Len(t, runs.sends, 1)
}
