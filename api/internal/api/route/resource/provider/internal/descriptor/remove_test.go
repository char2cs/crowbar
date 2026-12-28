package descriptor_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type removeCase struct {
	name       string
	err        error
	wantStatus int
	wantBody   string
}

func TestRemoveAnswers(t *testing.T) {
	inUse := problem.New(problem.Conflict, "This agent has running chats.")
	tests := []removeCase{
		{name: "removed", wantStatus: http.StatusOK, wantBody: `{"success":true,"data":{"id":"mine"}}`},
		{
			name:       "a refusal keeps its status and its sentence",
			err:        fmt.Errorf("agent: %w", inUse),
			wantStatus: http.StatusConflict,
			wantBody:   `{"success":false,"error":"This agent has running chats.","code":"conflict"}`,
		},
		{
			name:       "engine failure is reported",
			err:        errEngine,
			wantStatus: http.StatusInternalServerError,
			wantBody:   `{"success":false,"error":"provider: remove descriptor: engine failed","code":"internal"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeEngine{err: tt.err}

			rec := serve(t, newEngine(t, fake), http.MethodDelete, "/providers/descriptors/mine", "")

			require.Equal(t, tt.wantStatus, rec.Code)
			require.JSONEq(t, tt.wantBody, rec.Body.String())
			require.Equal(t, []string{"mine"}, fake.removed)
		})
	}
}
