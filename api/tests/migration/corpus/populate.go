package corpus

import (
	"fmt"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/tally"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/record"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/scenario"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/history"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/draft"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrTooSmall = problem.New(problem.InvalidArgument, "corpus: the thread count is below the threads its fixed shapes need")

func populate(
	b *draft.Builder,
) error {
	history.AddTerminalProfiles(b)
	scenario.AddMainSpace(b)
	scenario.AddDeletingSpace(b)
	scenario.AddScratchSpace(b)
	scenario.AddUnplaced(b)
	record.AddOperations(b)
	record.AddReviews(b)
	record.AddSettings(b)
	remaining := b.Spec.Threads - tally.Of(b.World).Threads
	if remaining < 0 {
		return fmt.Errorf("corpus: %d threads requested, the shapes need %d: %w",
			b.Spec.Threads, b.Spec.Threads-remaining, ErrTooSmall)
	}
	scenario.AddBulk(b, remaining)
	record.AddShellFiles(b)
	return nil
}
