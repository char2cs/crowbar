package report

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/change"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/count"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ledger"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/run"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/step"
)

func minute(
	n int,
) time.Time {
	return time.Date(2026, time.October, 17, 9, 0, 0, 0, time.UTC).Add(time.Duration(n) * time.Minute)
}

func render(
	tb testing.TB,
	r Report,
) []string {
	tb.Helper()
	var out bytes.Buffer
	require.NoError(tb, r.Render(&out))
	return strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
}

func pendingReport() Report {
	return Report{
		Home: "/home/me/.crowbar", Layout: 0, Known: 1,
		Steps: []StepPlan{
			{
				Step: step.Step{Number: 2, Name: "workspace-paths-table", Phase: step.PreOpen, From: 0, To: 0},
				Plan: change.Plan{
					Actions:       []change.Action{{Kind: change.Convert, Subject: "state/view.db: drop table workspace_paths", Count: change.Unknown}},
					RewritesState: true,
				},
			},
			{
				Step: step.Step{Number: 3, Name: "chat-types", Phase: step.PostOpen, From: 1, To: 1},
				Plan: change.Plan{Actions: []change.Action{
					{Kind: change.Delete, Subject: "state/upgrades/chat-types", Count: 1},
					{Kind: change.Convert, Subject: "chats", Count: 12},
				}},
			},
		},
		Backup: BackupPlan{Required: true, Bytes: 2048, FreeBytes: 1 << 30},
	}
}

func TestRender_Format(t *testing.T) {
	lines := render(t, pendingReport())

	assert.Contains(t, lines, "home      /home/me/.crowbar")
	assert.Contains(t, lines, "layout    0 (legacy)   this binary knows up to 1")
	assert.Contains(t, lines, "lock      free")
	assert.Contains(t, lines, "last run  none")
	assert.Contains(t, lines, "2 pending steps, in execution order")
	assert.Contains(t, lines, "  #2 workspace-paths-table   pre-open   layout 0")
	assert.Contains(t, lines, "  #3 chat-types   post-open   layout 1")
	assert.Contains(t, lines, "    convert  state/view.db: drop table workspace_paths  ?")
	assert.Contains(t, lines, "    delete   state/upgrades/chat-types  1")
	assert.Contains(t, lines, "    convert  chats                      12")
	assert.Contains(t, lines, "state backup  required   2.0 KiB to copy, 1.0 GiB free")
	assert.NotContains(t, lines, "nothing to do")
}

func TestRender_Order(t *testing.T) {
	lines := render(t, pendingReport())

	at := func(line string) int { return lineIndex(t, lines, line) }
	assert.Less(t, at("lock      free"), at("last run  none"))
	assert.Less(t, at("last run  none"), at("2 pending steps, in execution order"))
	assert.Less(t, at("2 pending steps, in execution order"), at("  #2 workspace-paths-table   pre-open   layout 0"))
	assert.Less(t, at("  #2 workspace-paths-table   pre-open   layout 0"), at("  #3 chat-types   post-open   layout 1"))
	assert.Less(t, at("  #3 chat-types   post-open   layout 1"), at("state backup  required   2.0 KiB to copy, 1.0 GiB free"))
}

func TestRender_NothingToDoIsOneLine(t *testing.T) {
	lines := render(t, Report{Home: "/h", Layout: 1, Known: 1})

	assert.Contains(t, lines, "layout    1   this binary knows up to 1")
	assert.Contains(t, lines, "nothing to do")
	for _, line := range lines {
		assert.NotContains(t, line, "pending")
		assert.NotContains(t, line, "state backup")
	}
}

func TestRender_OnePendingStepIsSingular(t *testing.T) {
	r := pendingReport()
	r.Steps = r.Steps[:1]

	assert.Contains(t, render(t, r), "1 pending step, in execution order")
}

func TestRender_ABumpShowsBothLayouts(t *testing.T) {
	r := Report{Home: "/h", Known: 1, Steps: []StepPlan{
		{Step: step.Step{Number: 7, Name: "split-db", Phase: step.PreOpen, From: 0, To: 1}, Plan: change.Plan{}},
	}}

	lines := render(t, r)

	assert.Contains(t, lines, "  #7 split-db   pre-open   layout 0 -> 1")
	assert.Contains(t, lines, "    (nothing to change)")
}

func TestRender_StateBackup(t *testing.T) {
	r := pendingReport()

	t.Run("not needed", func(t *testing.T) {
		r.Backup = BackupPlan{}

		assert.Contains(t, render(t, r), "state backup  not needed")
	})

	t.Run("kept from an earlier attempt, so nothing is copied", func(t *testing.T) {
		r.Backup = BackupPlan{Kept: "20261017T090000.000000000Z"}

		lines := render(t, r)

		assert.Contains(t, lines, "state backup  kept from run 20261017T090000.000000000Z")
		assert.NotContains(t, strings.Join(lines, "\n"), "to copy")
	})
}

func TestRender_LockHeld(t *testing.T) {
	r := pendingReport()
	r.LockHeld = true

	assert.Contains(t, render(t, r), "lock      held by another crowbar process")
}

func TestRender_LastRun(t *testing.T) {
	r := pendingReport()

	t.Run("a finished run", func(t *testing.T) {
		r.Last = &run.Summary{
			ID: "r1", Version: "v1", Outcome: ledger.OutcomeCompleted, LayoutFrom: 0, LayoutTo: 1,
			Start: minute(0), End: minute(1), Counts: count.Counts{"b": 2, "a": 1},
		}

		assert.Contains(t, render(t, r), "last run  r1   completed   layout 0 -> 1   version v1   counts a=1 b=2")
	})

	t.Run("a run that never ended", func(t *testing.T) {
		r.Last = &run.Summary{ID: "r2", LayoutFrom: 1, Start: minute(0), Counts: count.Counts{}}

		assert.Contains(t, render(t, r), "last run  r2   not finished   layout 1")
	})

	t.Run("a failed run says why", func(t *testing.T) {
		r.Last = &run.Summary{
			ID: "r3", Outcome: ledger.OutcomeFailed, Error: "disk full", Start: minute(0), End: minute(1), Counts: count.Counts{},
		}

		assert.Contains(t, render(t, r), "last run  r3   failed   layout 0 -> 0   error: disk full")
	})
}

type failingWriter struct{}

func (failingWriter) Write(
	[]byte,
) (
	int,
	error,
) {
	return 0, errors.New("broken pipe")
}

func TestRender_ReturnsTheWriteError(t *testing.T) {
	err := pendingReport().Render(failingWriter{})

	require.ErrorContains(t, err, "broken pipe")
}

func TestRender_ListsTheBackupsOnDiskEvenWithNothingToDo(t *testing.T) {
	lines := render(t, Report{
		Home: "/home/me/.crowbar", Layout: 1, Known: 1,
		Backups:     []BackupFile{{Path: "/home/me/.crowbar/migrate/backups/20261106T101010.000000000Z.tar.gz", Bytes: 5 << 20}},
		RestoreNote: "/home/me/.crowbar/migrate/backups/README.txt",
	})

	assert.Contains(t, lines, "nothing to do")
	assert.Contains(t, lines, "backups on disk, newest kept   restore: see /home/me/.crowbar/migrate/backups/README.txt")
	assert.Contains(t, lines, "  /home/me/.crowbar/migrate/backups/20261106T101010.000000000Z.tar.gz  5.0 MiB")
}

func TestRender_StateBackupSizeNeverGoesNegative(t *testing.T) {
	tests := []struct {
		name  string
		bytes int64
		want  string
	}{
		{name: "negative", bytes: -5, want: "state backup  required   0 B to copy, 1.0 GiB free"},
		{name: "zero", bytes: 0, want: "state backup  required   0 B to copy, 1.0 GiB free"},
		{name: "positive", bytes: 2048, want: "state backup  required   2.0 KiB to copy, 1.0 GiB free"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := pendingReport()
			r.Backup = BackupPlan{Required: true, Bytes: tt.bytes, FreeBytes: 1 << 30}

			assert.Contains(t, render(t, r), tt.want)
		})
	}
}

func lineIndex(
	t *testing.T,
	lines []string,
	line string,
) int {
	t.Helper()
	index := slices.Index(lines, line)
	if index < 0 {
		t.Fatalf("line %q is missing", line)
	}
	return index
}
