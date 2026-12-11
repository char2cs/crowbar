package thread_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func TestRows(t *testing.T) {
	tests := []struct {
		name       string
		query      string
		page       model.FeedRowsPageView
		err        error
		wantStatus int
		wantAsked  [2]int64
		wantBody   string
	}{
		{
			"answers the turns before a row and whether more remain", "?before=9&bytes=100",
			model.FeedRowsPageView{Rows: []ledger.Row{{Seq: 5}}, From: 5},
			nil, http.StatusOK,
			[2]int64{9, 100},
			`"more":true`,
		},
		{"defaults before and bytes", "", model.FeedRowsPageView{From: 0}, nil, http.StatusOK, [2]int64{0, 256 << 10}, `"more":false`},
		{"refuses a non numeric before", "?before=x", model.FeedRowsPageView{}, nil, http.StatusBadRequest, [2]int64{}, "invalid_argument"},
		{"refuses a non numeric bytes", "?bytes=x", model.FeedRowsPageView{}, nil, http.StatusBadRequest, [2]int64{}, "invalid_argument"},
		{"reports a usecase failure", "", model.FeedRowsPageView{}, errors.New("ledger"), http.StatusInternalServerError, [2]int64{0, 256 << 10}, "internal"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			feeds := &fakeFeeds{page: tt.page, err: tt.err}
			engine := feedEngine(t, feeds, &fakeArtifacts{}, &fakeSlash{})

			rec := serve(t, engine, http.MethodGet, "/"+threadID+"/rows"+tt.query, "")

			require.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			require.Contains(t, rec.Body.String(), tt.wantBody)
			require.Equal(t, tt.wantAsked, feeds.asked)
		})
	}
}
