package runner_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	hookaccess "github.com/char2cs/crowbar/api/internal/app/access/hook"
	"github.com/char2cs/crowbar/api/internal/app/model/hookview"
)

var errBoom = errors.New("boom")

func TestServeHook_ReplyShapes(t *testing.T) {
	tests := []struct {
		name       string
		hooks      *fakeHooks
		answers    *fakeAnswers
		wantStatus int
		wantBody   string
		wantAsked  []string
	}{
		{
			name:       "reply body is returned as json",
			hooks:      &fakeHooks{reply: hookview.ReplyView{Body: []byte(`{"decision":"allow"}`)}},
			answers:    &fakeAnswers{},
			wantStatus: http.StatusOK,
			wantBody:   `{"decision":"allow"}`,
		},
		{
			name:       "no reply is an empty 200",
			hooks:      &fakeHooks{},
			answers:    &fakeAnswers{},
			wantStatus: http.StatusOK,
		},
		{
			name:       "an ask nobody holds is an empty 200",
			hooks:      &fakeHooks{reply: hookview.ReplyView{AskID: "a1"}},
			answers:    &fakeAnswers{},
			wantStatus: http.StatusOK,
		},
		{
			name:       "a held ask waits and returns its answer",
			hooks:      &fakeHooks{reply: hookview.ReplyView{AskID: "a1"}},
			answers:    &fakeAnswers{held: true, stdout: []byte(`{"ok":true}`)},
			wantStatus: http.StatusOK,
			wantBody:   `{"ok":true}`,
			wantAsked:  []string{"a1"},
		},
		{
			name:       "a held ask answered with nothing is an empty 200",
			hooks:      &fakeHooks{reply: hookview.ReplyView{AskID: "a1"}},
			answers:    &fakeAnswers{held: true},
			wantStatus: http.StatusOK,
			wantAsked:  []string{"a1"},
		},
		{
			name:       "a failed wait is an error",
			hooks:      &fakeHooks{reply: hookview.ReplyView{AskID: "a1"}},
			answers:    &fakeAnswers{held: true, err: errBoom},
			wantStatus: http.StatusInternalServerError,
			wantBody:   `{"success":false,"error":"boom","code":"internal"}`,
			wantAsked:  []string{"a1"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			router := newRouter(&fakeMCP{}, tc.hooks, tc.answers)

			rec := send(t, router, http.MethodPost, hookURL, `{}`, map[string]string{"X-Crowbar-Runner-Token": "tok"})

			assert.Equal(t, tc.wantStatus, rec.Code)
			assert.Equal(t, tc.wantAsked, tc.answers.asked)
			assert.Equal(t, tc.wantBody, rec.Body.String())
		})
	}
}

func TestServeHook_PassesTheRequestToAccess(t *testing.T) {
	hooks := &fakeHooks{}
	router := newRouter(&fakeMCP{}, hooks, &fakeAnswers{})

	send(t, router, http.MethodPost, hookURL, `{"x":1}`, map[string]string{"X-Crowbar-Runner-Token": "tok"})

	require.Len(t, hooks.got, 1)
	got := hooks.got[0]
	assert.Equal(t, "tok", got.Token)
	assert.Equal(t, "r1", got.RunnerID)
	assert.Equal(t, "claude", got.Provider)
	assert.Equal(t, "Stop", got.Event)
	assert.Equal(t, `{"x":1}`, string(got.Body))
}

func TestServeHook_MissingTokenNeverReachesAccess(t *testing.T) {
	hooks := &fakeHooks{}
	router := newRouter(&fakeMCP{}, hooks, &fakeAnswers{})

	rec := send(t, router, http.MethodPost, hookURL, `{}`, nil)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.Equal(t, []hookaccess.Request(nil), hooks.got)
}

type blockingAnswers struct {
	entered chan struct{}
}

func (b blockingAnswers) Holds(
	_ string,
) bool {
	return true
}

func (b blockingAnswers) Await(
	ctx context.Context,
	_ string,
) (
	hookview.AnswerView,
	error,
) {
	close(b.entered)
	<-ctx.Done()
	return hookview.AnswerView{}, ctx.Err()
}

func TestServeHook_HeldHookEndsWithTheClient(t *testing.T) {
	answers := blockingAnswers{entered: make(chan struct{})}
	router := newRouter(&fakeMCP{}, &fakeHooks{reply: hookview.ReplyView{AskID: "a1"}}, answers)
	ctx, cancel := context.WithCancel(t.Context())
	req := httptest.NewRequestWithContext(ctx, http.MethodPost, hookURL, strings.NewReader(`{}`))
	req.Header.Set("X-Crowbar-Runner-Token", "tok")
	rec := httptest.NewRecorder()
	done := make(chan struct{})

	go func() {
		defer close(done)
		router.ServeHTTP(rec, req)
	}()
	<-answers.entered
	cancel()
	<-done

	assert.Empty(t, rec.Body.String())
}
