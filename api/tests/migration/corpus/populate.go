package corpus

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrTooSmall = problem.New(problem.InvalidArgument, "corpus: the thread count is below the threads its fixed shapes need")

func populate(
	b *corpusBuilder,
) error {
	addTerminalProfiles(b)
	addMainSpace(b)
	addDeletingSpace(b)
	addScratchSpace(b)
	addUnplaced(b)
	addOperations(b)
	addReviews(b)
	addSettings(b)
	remaining := b.spec.Threads - tallyCorpus(b.world).Threads
	if remaining < 0 {
		return fmt.Errorf("corpus: %d threads requested, the shapes need %d: %w",
			b.spec.Threads, b.spec.Threads-remaining, ErrTooSmall)
	}
	addBulk(b, remaining)
	addShellFiles(b)
	return nil
}
