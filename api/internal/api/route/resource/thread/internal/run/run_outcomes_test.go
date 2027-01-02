package run_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/run"
	"github.com/char2cs/crowbar/api/internal/app/model/threadview"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	threadprompt "github.com/char2cs/crowbar/api/internal/app/usecase/thread/message"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
)

type spaceReads struct {
	read.Read
}

func (spaceReads) Get(
	_ context.Context,
	id string,
) (
	threadview.View,
	error,
) {
	return threadview.View{ID: id, Space: "space"}, nil
}

type askedPrompts struct {
	threadprompt.Prompts

	asked []string
}

func (p *askedPrompts) Outcomes(
	_ context.Context,
	_ string,
	requestIDs []string,
) (
	outcomes map[string]ledgerprompt.Outcome,
	err error,
) {
	p.asked = requestIDs
	return map[string]ledgerprompt.Outcome{"r-1": {State: ledgerprompt.FateRetracted, TakeBack: "tb-1"}}, nil
}

func TestOutcomes_AnswersWhatBecameOfEachRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		name       string
		space      string
		wantStatus int
		wantAsked  []string
		wantBody   string
	}{
		{"asked in its own space", "space", http.StatusOK, []string{"r-1", "r-2"}, `"r-1":{"state":"retracted","takeBack":"tb-1"}`},
		{"asked in another space", "other", http.StatusNotFound, nil, `"code"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prompts, engine, rec := &askedPrompts{}, gin.New(), httptest.NewRecorder()
			run.Register(engine.Group("/v1"), usecase.Usecase{Reads: spaceReads{}, Prompts: prompts})
			path := "/v1/spaces/" + tt.space + "/threads/t-1/prompt-outcomes?requestId=r-1&requestId=r-2"

			engine.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))

			require.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			require.Equal(t, tt.wantAsked, prompts.asked)
			require.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}
