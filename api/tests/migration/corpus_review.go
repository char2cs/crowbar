package migration

import (
	"fmt"
	"path/filepath"
	"strings"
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
		if ws.Provisioning != legacyProvisioned || index%corpusReviewEvery != 0 {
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
	ws legacyWorkspace,
) {
	created := b.clock()
	b.world.reviews = append(b.world.reviews, legacyReviewThread{
		ID:         b.id("review"),
		WsID:       ws.ID,
		FilePath:   "src/main.go",
		LineNumber: corpusReviewLine,
		StartLine:  corpusReviewLine,
		EndLine:    corpusReviewLine,
		Side:       legacyReviewSideRight,
		Status:     legacyReviewOpen,
		Messages: []legacyReviewMessage{
			{ID: b.id("message"), Author: "reviewer", Body: "please check this", CreatedAt: created},
		},
		CreatedAt: created,
	})
}
