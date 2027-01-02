package record_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCreateAnswers201WithTheThread(t *testing.T) {
	fake := newFake()
	body := `{"id":"` + threadID + `","folder":"f1","parentThreadId":"p1","provider":"claude","prompt":"hi","surface":"terminal","footers":[{"ext":"git","submit":"git.new-thread","values":{"a":1}}]}`

	rec := serve(t, newEngine(t, fake), http.MethodPost, "", body)

	require.Equal(t, http.StatusCreated, rec.Code)
	require.Contains(t, rec.Body.String(), `"id":"`+threadID+`"`)
	require.Contains(t, rec.Body.String(), `"spaceId":"`+spaceID+`"`)
	require.Contains(t, rec.Body.String(), `"surface":"terminal"`)
	require.NotContains(t, rec.Body.String(), "workspace")
	require.NotContains(t, rec.Body.String(), "repo")
}

func TestCreatePassesWhatWasChosenAndTheMessageID(t *testing.T) {
	fake := newFake()
	body := `{"id":"` + threadID + `","model":"opus","effort":"high","permissionLevel":"guarded","promptId":"first"}`

	rec := serve(t, newEngine(t, fake), http.MethodPost, "", body)

	require.Equal(t, http.StatusCreated, rec.Code)
	require.Equal(t, "opus", fake.request.Model)
	require.Equal(t, "high", fake.request.Effort)
	require.Equal(t, "guarded", fake.request.PermissionLevel)
	require.Equal(t, "first", fake.request.PromptID)
}

func TestCreateRepeatReturnsTheSameThreadAndStartsNothingNew(t *testing.T) {
	fake := newFake()
	engine := newEngine(t, fake)
	body := `{"id":"` + threadID + `","folder":"f1","prompt":"hi"}`

	first := serve(t, engine, http.MethodPost, "", body)
	second := serve(t, engine, http.MethodPost, "", body)

	require.Equal(t, http.StatusCreated, first.Code)
	require.Equal(t, http.StatusCreated, second.Code)
	require.JSONEq(t, first.Body.String(), second.Body.String())
	require.Equal(t, 1, fake.creates)
}

func TestCreateFailures(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		err        error
		wantStatus int
	}{
		{"malformed body", `{`, nil, http.StatusBadRequest},
		{"usecase failure", `{"id":"x"}`, errEngine, http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFake()
			fake.err = tt.err

			rec := serve(t, newEngine(t, fake), http.MethodPost, "", tt.body)

			require.Equal(t, tt.wantStatus, rec.Code)
			require.Zero(t, fake.creates)
		})
	}
}
