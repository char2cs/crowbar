package decoration_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/decorationview"
)

const benchRows = 2000

func benchView() (view decorationview.SnapshotView) {
	view.Revision = 1
	for i := range benchRows {
		view.Entries = append(view.Entries, decorationview.EntryView{
			Owner:      "git",
			Space:      "s1",
			TargetKind: "thread",
			TargetID:   fmt.Sprintf("t%d", i),
			Surface:    "row.badges",
			Items:      []byte(`[{"text":"M","tone":"warning"}]`),
		})
	}
	return view
}

func BenchmarkSnapshotRoute(b *testing.B) {
	engine := newRouter(&fakeAccess{view: benchView()})
	b.ReportAllocs()
	for b.Loop() {
		rec := get(engine, "/v1/spaces/s1/decorations")
		require.Equal(b, http.StatusOK, rec.Code)
	}
}
