package migration

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain"
)

const (
	corpusViewedFile  = "review-viewed.json"
	corpusViewedMark  = "M||1|0"
	corpusReviewLine  = 12
	corpusReviewEvery = 7
)

func (b *corpusBuilder) addReviews() {
	var viewed []string
	for index, ws := range b.world.workspaces {
		if ws.Provisioning != domain.WorkspaceProvisioned || index%corpusReviewEvery != 0 {
			continue
		}
		b.addReviewThread(ws)
		marks := fmt.Sprintf(`%q:{"README.md":%q,"src/main.go":%q}`, ws.ID, corpusViewedMark, corpusViewedMark)
		viewed = append(viewed, marks)
	}
	b.file(filepath.Join("shell", corpusViewedFile), "{"+strings.Join(viewed, ",")+"}")
}

func (b *corpusBuilder) addReviewThread(
	ws domain.Workspace,
) {
	created := b.clock()
	b.world.reviews = append(b.world.reviews, domain.ReviewThread{
		ID:         b.id("review"),
		WsID:       ws.ID,
		FilePath:   "src/main.go",
		LineNumber: corpusReviewLine,
		StartLine:  corpusReviewLine,
		EndLine:    corpusReviewLine,
		Side:       domain.ReviewSideRight,
		Status:     domain.ReviewThreadStatusOpen,
		Messages: []domain.ReviewMessage{
			{ID: b.id("message"), Author: "reviewer", Body: "please check this", CreatedAt: created},
		},
		CreatedAt: created,
	})
}
