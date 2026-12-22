package record

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/draft"

	"github.com/char2cs/crowbar/api/tests/migration/legacy"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/thread"
)

const (
	corpusViewedFile  = "review-viewed.json"
	corpusViewedMark  = "M||1|0"
	corpusReviewLine  = 12
	corpusReviewEvery = 7
)

func AddReviews(
	b *draft.Builder,
) {
	var viewed []string
	for index, ws := range b.World.Workspaces {
		if ws.Provisioning != legacy.Provisioned || index%corpusReviewEvery != 0 {
			continue
		}
		addReviewThread(b, ws)
		marks := fmt.Sprintf(`%q:{"README.md":%q,"src/main.go":%q}`, ws.ID, corpusViewedMark, corpusViewedMark)
		viewed = append(viewed, marks)
	}
	b.File(filepath.Join("shell", corpusViewedFile), "{"+strings.Join(viewed, ",")+"}")
}

func addReviewThread(
	b *draft.Builder,
	ws legacy.Workspace,
) {
	created := b.Clock()
	b.World.Reviews = append(b.World.Reviews, thread.ReviewThread{
		ID:         b.ID("review"),
		WsID:       ws.ID,
		FilePath:   "src/main.go",
		LineNumber: corpusReviewLine,
		StartLine:  corpusReviewLine,
		EndLine:    corpusReviewLine,
		Side:       thread.ReviewSideRight,
		Status:     thread.ReviewOpen,
		Messages: []thread.ReviewMessage{
			{ID: b.ID("message"), Author: "reviewer", Body: "please check this", CreatedAt: created},
		},
		CreatedAt: created,
	})
}
