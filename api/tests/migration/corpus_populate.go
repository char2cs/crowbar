package migration

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrCorpusTooSmall = problem.New(problem.InvalidArgument, "corpus: the thread count is below the threads its fixed shapes need")

func (b *corpusBuilder) populate() error {
	b.addTerminalProfiles()
	b.addMainSpace()
	b.addDeletingSpace()
	b.addScratchSpace()
	b.addUnplaced()
	b.addOperations()
	b.addReviews()
	b.addSettings()
	remaining := b.spec.Threads - tallyCorpus(b.world).Threads
	if remaining < 0 {
		return fmt.Errorf("corpus: %d threads requested, the shapes need %d: %w",
			b.spec.Threads, b.spec.Threads-remaining, ErrCorpusTooSmall)
	}
	b.addBulk(remaining)
	b.addShellFiles()
	return nil
}
