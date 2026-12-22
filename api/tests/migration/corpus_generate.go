package migration

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/plan"
)

func GenerateCorpus(
	ctx context.Context,
	home string,
	spec plan.Spec,
) (
	counts plan.Counts,
	err error,
) {
	builder := newCorpusBuilder(spec, home)
	if err = populate(builder); err != nil {
		return plan.Counts{}, err
	}
	if err = writeCorpus(ctx, home, builder.world); err != nil {
		return plan.Counts{}, fmt.Errorf("corpus: write %s: %w", home, err)
	}
	return tallyCorpus(builder.world), nil
}

func writeCorpus(
	ctx context.Context,
	home string,
	world corpusWorld,
) error {
	state := filepath.Join(home, "state")
	if err := writeCorpusFiles(home, world); err != nil {
		return err
	}
	if err := writeCorpusEvents(ctx, filepath.Join(state, "events"), filepath.Join(state, "store"), world); err != nil {
		return err
	}
	if err := writeCorpusLedger(ctx, filepath.Join(state, "store", "chat_ledger.db"), world); err != nil {
		return err
	}
	return writeCorpusView(ctx, filepath.Join(state, "view.db"), world)
}
