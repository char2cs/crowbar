package migratetest

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

func NoPostOpen() migrate.PostOpenRunner {
	return postOpenFunc(func(
		context.Context,
		apply.Routines,
	) error {
		return nil
	})
}

func (f postOpenFunc) RunPostOpen(
	ctx context.Context,
	impls apply.Routines,
) error {
	return f(ctx, impls)
}

func Applied(
	tb testing.TB,
	h home.Home,
) (
	out map[int][]tally.Counts,
) {
	tb.Helper()
	out = map[int][]tally.Counts{}
	for _, r := range records(tb, h) {
		if r.Kind == "step.done" {
			out[r.Step] = append(out[r.Step], r.Counts)
		}
	}
	return out
}

func Notes(
	tb testing.TB,
	h home.Home,
) (
	out map[int]map[string]tally.Note,
) {
	tb.Helper()
	out = map[int]map[string]tally.Note{}
	for _, r := range records(tb, h) {
		if r.Kind != "note" {
			continue
		}
		if out[r.Step] == nil {
			out[r.Step] = map[string]tally.Note{}
		}
		out[r.Step][r.Key] = tally.Note{Detail: r.Detail, Counts: r.Counts}
	}
	return out
}

func records(
	tb testing.TB,
	h home.Home,
) (
	out []record,
) {
	tb.Helper()
	raw, err := os.ReadFile(filepath.Join(h.MigrateDir(), "ledger.jsonl"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		tb.Fatalf("migratetest: read ledger: %v", err)
	}
	lines := bufio.NewScanner(bytes.NewReader(raw))
	for lines.Scan() {
		var r record
		if err := json.Unmarshal(lines.Bytes(), &r); err != nil {
			tb.Fatalf("migratetest: ledger line %q: %v", lines.Text(), err)
		}
		out = append(out, r)
	}
	if err := lines.Err(); err != nil {
		tb.Fatalf("migratetest: scan ledger: %v", err)
	}
	return out
}
