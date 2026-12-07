package migration

import (
	"context"
	"fmt"
	"path/filepath"
)

func GenerateCorpus(
	ctx context.Context,
	home string,
	spec CorpusSpec,
) (
	counts CorpusCounts,
	err error,
) {
	builder := newCorpusBuilder(spec, home)
	if err = builder.populate(); err != nil {
		return CorpusCounts{}, err
	}
	if err = writeCorpus(ctx, home, builder.world); err != nil {
		return CorpusCounts{}, fmt.Errorf("corpus: write %s: %w", home, err)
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
