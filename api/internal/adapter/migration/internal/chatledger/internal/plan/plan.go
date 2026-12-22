package plan

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/legacydb"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/change"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

const ConverterVersion = 6

const ImportAttempts = 3

const LegacyRecords = "legacy_records"

func SkippedKey(chatID string) string { return "skipped/" + chatID }

func ChangedKey(chatID string) string { return "changed/" + chatID }

func (r Recorded) Owed(
	chatID string,
	n int64,
) Duty {
	counts, converted := r.Marked(chatID)
	if !converted {
		if note, skipped := r.Noted(SkippedKey(chatID)); skipped && note.Counts["converter"] == ConverterVersion {
			return DutyNone
		}
		return DutyConvert
	}
	known := counts[LegacyRecords]
	note, noted := r.Noted(ChangedKey(chatID))
	unchanged := known == 0 || n == known
	rechecked := noted && note.Counts[LegacyRecords] == n
	if unchanged || rechecked {
		return DutyNone
	}
	return DutyCatchUp
}

func Plan(
	ctx context.Context,
	env step.Env,
) (
	plan change.Plan,
	err error,
) {
	stamp, err := LegacyStamp(env.Home)
	if err != nil || stamp == "" {
		return change.Plan{}, err
	}
	note, ok := env.Notes[StampKey]
	seen := ok && note.Detail == stamp && note.Counts[RetryingChats] == 0
	if seen {
		return change.Plan{}, nil
	}
	counts, err := Census(ctx, env.Home)
	if err != nil {
		return change.Plan{}, err
	}
	r := recordedOf(env)
	owed := map[Duty]int64{}
	for chatID, n := range counts {
		owed[r.Owed(chatID, n)]++
	}
	ranBefore := len(env.Earlier)+len(env.Notes) > 0
	plan = owedActions(owed, ranBefore)
	changedSince := ranBefore && !seen
	if plan.Empty() && changedSince {
		plan.Actions = []change.Action{{Kind: change.Record, Subject: "legacy files changed since the last run", Count: 1}}
	}
	return plan, nil
}

func recordedOf(
	env step.Env,
) Recorded {
	return Recorded{
		Marked: func(key string) (
			tally.Counts,
			bool,
		) {
			c, ok := env.Earlier[key]
			return c, ok
		},
		Noted: func(key string) (
			tally.Note,
			bool,
		) {
			n, ok := env.Notes[key]
			return n, ok
		},
	}
}

func owedActions(
	owed map[Duty]int64,
	ranBefore bool,
) (
	plan change.Plan,
) {
	if n := owed[DutyConvert]; n > 0 {
		plan.Actions = append(plan.Actions, change.Action{Kind: change.Convert, Subject: "legacy chats → chat ledger", Count: n})
		plan.RewritesState = !ranBefore
		if plan.RewritesState {
			plan.BacksUp = []string{"chats/*/" + legacydb.PromptsDir}
		}
	}
	if n := owed[DutyCatchUp]; n > 0 {
		plan.Actions = append(plan.Actions, change.Action{
			Kind: change.Convert, Subject: "converted chats an older build added to", Count: n,
		})
	}
	return plan
}

func Settled(
	marks tally.Marks,
	notes map[string]tally.Note,
) bool {
	stamp, ran := notes[StampKey]
	if !ran || stamp.Counts[RetryingChats] > 0 {
		return false
	}
	for key := range notes {
		chatID, skipped := strings.CutPrefix(key, SkippedKey(""))
		if skipped && !marks.Done(chatID) {
			return false
		}
	}
	return true
}

const RetryingChats = "retrying_chats"

const StampKey = "legacy-files"

func LegacyStamp(h home.Home) (
	string,
	error,
) {
	paths := []string{
		filepath.Join(h.Store(), legacydb.ActivityDB), filepath.Join(h.Store(), legacydb.ActivityDB+"-wal"),
		filepath.Join(h.Store(), legacydb.RunnerDB), filepath.Join(h.Store(), legacydb.RunnerDB+"-wal"),
	}
	journals, err := filepath.Glob(filepath.Join(h.Root(), "chats", "*", legacydb.PromptsDir))
	if err != nil {
		return "", fmt.Errorf("chatledger: plan: %w", err)
	}
	var b strings.Builder
	found := false
	fmt.Fprintf(&b, "converter %d\n", ConverterVersion)
	for _, path := range append(paths, journals...) {
		info, err := os.Stat(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", fmt.Errorf("chatledger: plan: %w", err)
		}
		rel, err := filepath.Rel(h.Root(), path)
		if err != nil {
			return "", fmt.Errorf("chatledger: plan: %w", err)
		}
		fmt.Fprintf(&b, "%s %d %d\n", rel, info.Size(), info.ModTime().UnixNano())
		found = true
	}
	if !found {
		return "", nil
	}
	return b.String(), nil
}

func Census(
	ctx context.Context,
	h home.Home,
) (
	out map[string]int64,
	err error,
) {
	out = map[string]int64{}
	count := func(rows *sql.Rows) error {
		var chatID string
		var n int64
		if err := rows.Scan(&chatID, &n); err != nil {
			return fmt.Errorf("scan: %w", err)
		}
		out[chatID] += n
		return nil
	}
	for _, q := range []struct{ db, table string }{
		{legacydb.RunnerDB, "agent_chat_conversations"},
		{legacydb.ActivityDB, "agent_turns"},
		{legacydb.ActivityDB, "agent_tool_calls"},
		{legacydb.ActivityDB, "agent_subagents"},
		{legacydb.ActivityDB, "agent_interruptions"},
		{legacydb.ActivityDB, "agent_choices"},
	} {
		query := func(legacydb.ColumnSet) string {
			return "SELECT chat_id, count(*) FROM " + q.table + " WHERE chat_id != '' GROUP BY chat_id"
		}
		if err := legacydb.QueryLegacy(ctx, filepath.Join(h.Store(), q.db), q.table, count, query); err != nil {
			return nil, err
		}
	}
	journals, err := filepath.Glob(filepath.Join(h.Root(), "chats", "*", legacydb.PromptsDir, "*.json"))
	if err != nil {
		return nil, fmt.Errorf("chatledger: census: %w", err)
	}
	for _, path := range journals {
		if info, err := os.Lstat(path); err == nil && info.Mode().IsRegular() {
			out[filepath.Base(filepath.Dir(filepath.Dir(path)))]++
		}
	}
	return out, nil
}
