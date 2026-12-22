package migration

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/tests/migration/legacy"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/thread"
)

const (
	corpusViewedFile  = "review-viewed.json"
	corpusViewedMark  = "M||1|0"
	corpusReviewLine  = 12
	corpusReviewEvery = 7
)

func addReviews(
	b *corpusBuilder,
) {
	var viewed []string
	for index, ws := range b.world.workspaces {
		if ws.Provisioning != legacy.Provisioned || index%corpusReviewEvery != 0 {
			continue
		}
		addReviewThread(b, ws)
		marks := fmt.Sprintf(`%q:{"README.md":%q,"src/main.go":%q}`, ws.ID, corpusViewedMark, corpusViewedMark)
		viewed = append(viewed, marks)
	}
	b.file(filepath.Join("shell", corpusViewedFile), "{"+strings.Join(viewed, ",")+"}")
}

func addReviewThread(
	b *corpusBuilder,
	ws legacy.Workspace,
) {
	created := b.clock()
	b.world.reviews = append(b.world.reviews, thread.ReviewThread{
		ID:         b.id("review"),
		WsID:       ws.ID,
		FilePath:   "src/main.go",
		LineNumber: corpusReviewLine,
		StartLine:  corpusReviewLine,
		EndLine:    corpusReviewLine,
		Side:       thread.ReviewSideRight,
		Status:     thread.ReviewOpen,
		Messages: []thread.ReviewMessage{
			{ID: b.id("message"), Author: "reviewer", Body: "please check this", CreatedAt: created},
		},
		CreatedAt: created,
	})
}
