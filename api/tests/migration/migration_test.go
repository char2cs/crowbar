package migration_test

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	legacy "github.com/char2cs/crowbar/api/internal/adapter/migration"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/domain/tree"
	"github.com/char2cs/crowbar/api/internal/testutil/migratetest"
	"github.com/char2cs/crowbar/api/tests/migration"
)

const (
	migrationBudget = 30 * time.Second
	corpusSeed      = 1
	raceSlowdown    = 10
	chatsDir        = "chats"
	threadsDir      = "threads"
	attachmentsDir  = "attachments"
	relayDir        = "relay"
	terminalDir     = "terminal"
	bufferSuffix    = ".buf"
	handoffPrefix   = "handoff:"
	handoffLocks    = "locks/"
	handoffMoves    = "move/"
	homeToken       = "<home>"
	treeNodes       = "nodes"
	treeFolders     = "folders"
)

var errKilled = errors.New("killed at a durable write")

type rig struct {
	puts   map[string]int
	values map[string][]byte
	seen   int
	killAt int
}

func newRig() *rig {
	return &rig{puts: map[string]int{}, values: map[string][]byte{}}
}

func (r *rig) put(
	key string,
) error {
	r.seen++
	if r.seen == r.killAt {
		return errKilled
	}
	r.puts[key]++
	return nil
}

func (r *rig) keys(
	prefix string,
) (
	found []string,
) {
	for key := range r.puts {
		if strings.HasPrefix(key, prefix) {
			found = append(found, key)
		}
	}
	return found
}

func (r *rig) Put(
	_ context.Context,
	key string,
	value []byte,
) error {
	r.values[key] = value
	return r.put(handoffPrefix + key)
}

func (r *rig) Move(
	_ context.Context,
	thread domain.ThreadID,
	_ string,
) error {
	return r.put("move:" + thread.String())
}

func (r *rig) PutFolder(
	_ context.Context,
	write legacy.FolderWrite,
) error {
	return r.put("folder:" + write.Folder.ID)
}

func (r *rig) MintThread(
	_ context.Context,
	thread legacy.FolderThread,
) error {
	return r.put("minted:" + thread.ID.String())
}

func (r *rig) PutThread(
	_ context.Context,
	write legacy.ThreadWrite,
) error {
	return r.put("thread:" + write.Record.ID.String())
}

func (r *rig) PutOperation(
	_ context.Context,
	op operation.Operation,
) error {
	return r.put("operation:" + string(op.State) + ":" + op.ID)
}

func (r *rig) DropLegacy(
	context.Context,
) error {
	return r.put("drop-legacy")
}

func (r *rig) Close() error {
	return nil
}

type spaceSession struct {
	*rig
}

func (s spaceSession) PutSpace(
	_ context.Context,
	sp space.Space,
) error {
	return s.put("space:" + sp.ID)
}

func (s spaceSession) PutFolder(
	_ context.Context,
	f folder.Folder,
) error {
	return s.put("user-folder:" + f.ID)
}

type opener[S any] struct {
	session S
}

func (o opener[S]) Open(
	context.Context,
	home.Home,
) (
	S,
	error,
) {
	return o.session, nil
}

type clock struct{}

func (clock) Now() time.Time {
	return time.Date(2026, time.December, 8, 9, 0, 0, 0, time.UTC)
}

type legacyWorld struct {
	snapshot legacy.LegacySnapshot
	records  legacy.LegacyRecords
	chats    []domain.Chat
	ledgers  map[string][]ledger.Row
	ops      []domain.Operation
}

func (w legacyWorld) Snapshot(
	context.Context,
	home.Home,
) (
	legacy.LegacySnapshot,
	error,
) {
	return w.snapshot, nil
}

func (w legacyWorld) Chats(
	context.Context,
	home.Home,
) (
	[]domain.Chat,
	error,
) {
	return w.chats, nil
}

func (w legacyWorld) Rows(
	_ context.Context,
	chatID string,
) (
	[]ledger.Row,
	error,
) {
	return w.ledgers[chatID], nil
}

func (w legacyWorld) Operations(
	context.Context,
	home.Home,
) (
	[]domain.Operation,
	error,
) {
	return w.ops, nil
}

type cachedPlacements struct {
	home legacy.LegacyHome
}

func (c cachedPlacements) Chats(
	context.Context,
) (
	chats []legacy.LegacyChat,
	unread []string,
	err error,
) {
	return c.home.Chats, c.home.UnreadChats, nil
}

func (c cachedPlacements) Nodes(
	context.Context,
) (
	nodes []tree.Node,
	err error,
) {
	return c.home.Nodes, nil
}

type corpusTrees struct {
	legacy.LegacyPlacements
	path string
}

func (c corpusTrees) Nodes(
	ctx context.Context,
) (
	[]tree.Node,
	error,
) {
	return treeRows[tree.Node](ctx, c.path, treeNodes)
}

func (c corpusTrees) Folders(
	ctx context.Context,
) (
	[]tree.Folder,
	error,
) {
	return treeRows[tree.Folder](ctx, c.path, treeFolders)
}

const treeQuery = `SELECT item.value FROM events,
	json_each(events.data, '$.patches') AS patch,
	json_each(json_extract(patch.value, '$.value')) AS item
	WHERE json_extract(patch.value, '$.path') = ?
	ORDER BY json_extract(item.value, '$.id')`

func treeRows[T any](
	ctx context.Context,
	file string,
	field string,
) (
	items []T,
	err error,
) {
	db, err := sql.Open("sqlite", file)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	rows, err := db.QueryContext(ctx, treeQuery, "/"+field)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		var item T
		var data []byte
		if err = rows.Scan(&data); err != nil {
			return nil, err
		}
		if err = json.Unmarshal(data, &item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func readWorld(
	t *testing.T,
	h home.Home,
) (
	w legacyWorld,
) {
	t.Helper()
	state := filepath.Join(h.Root(), "state")
	view := openGorm(t, filepath.Join(state, "view.db"))
	trees := corpusTrees{
		LegacyPlacements: legacy.NewLegacyEventPlacements(
			filepath.Join(state, "events", "agent_chat.db"),
			filepath.Join(state, "events", "node.db"),
		),
		path: filepath.Join(state, "events", "tree.db"),
	}
	w.records = legacy.NewLegacyStoreRecords(view, openGorm(t, filepath.Join(state, "store", "workspace.db")))
	snapshot, err := legacy.ReadLegacy(t.Context(), legacy.LegacySources{Records: w.records, Placements: trees, Folders: trees})
	require.NoError(t, err)
	w.snapshot = snapshot
	require.NoError(t, view.WithContext(t.Context()).Find(&w.ops).Error)
	w.chats = readChats(t, filepath.Join(state, "store", "agent_chat.db"))
	w.ledgers = readLedgers(t, filepath.Join(state, "store", "chat_ledger.db"))
	return w
}

func openGorm(
	t *testing.T,
	file string,
) *gorm.DB {
	t.Helper()
	db, err := storesqlite.OpenDB(file)
	require.NoError(t, err)
	t.Cleanup(func() {
		sqlDB, dbErr := db.DB()
		require.NoError(t, dbErr)
		require.NoError(t, sqlDB.Close())
	})
	return db
}

func readChats(
	t *testing.T,
	file string,
) (
	chats []domain.Chat,
) {
	t.Helper()
	for _, data := range texts(t, file, "SELECT data FROM agent_chats_read ORDER BY id") {
		var chat domain.Chat
		require.NoError(t, json.Unmarshal([]byte(data), &chat))
		chats = append(chats, chat)
	}
	return chats
}

func readLedgers(
	t *testing.T,
	file string,
) (
	rows map[string][]ledger.Row,
) {
	t.Helper()
	rows = map[string][]ledger.Row{}
	found, err := openRead(t, file).QueryContext(t.Context(),
		"SELECT chat_id, seq, kind, turn_id, scope, at, body FROM chat_ledger ORDER BY chat_id, seq")
	require.NoError(t, err)
	defer func() { require.NoError(t, found.Close()) }()
	for found.Next() {
		var row ledger.Row
		var kind string
		var at int64
		var body []byte
		require.NoError(t, found.Scan(&row.ChatID, &row.Seq, &kind, &row.TurnID, &row.Scope, &at, &body))
		row.Kind, row.At, row.Body = ledger.Kind(kind), time.UnixMicro(at).UTC(), body
		rows[row.ChatID] = append(rows[row.ChatID], row)
	}
	require.NoError(t, found.Err())
	return rows
}

func (w legacyWorld) impls(
	r *rig,
) (
	impls migrate.Impls,
) {
	impls = legacy.Impls()
	impls[legacy.StepSpaces] = legacy.SpacesImpl(w, opener[legacy.SpaceSession]{spaceSession{r}})
	impls[legacy.StepFolders] = chain(
		legacy.FoldersImpl(w, w, opener[legacy.FolderSession]{r}),
		legacy.PendingImpl(w, w, opener[legacy.PendingSession]{r}, clock{}),
	)
	impls[legacy.StepThreads] = legacy.ThreadsImpl(w, w, opener[legacy.ThreadSession]{r})
	impls[legacy.StepSplitViewDB] = legacy.SplitImpl()
	impls[legacy.StepThreadData] = legacy.ThreadDataImpl()
	impls[legacy.StepHandOff] = chain(
		legacy.HandoffImpl(legacy.HandoffSources{Records: w.records, Placements: cachedPlacements{w.snapshot.Home}, Ledger: w, Store: r}),
		legacy.MoveImpl(w, w, w, r),
	)
	impls[legacy.StepDrop] = legacy.DropImpl(w, opener[legacy.DropSession]{r})
	return impls
}

func chain(
	impls ...migrate.Impl,
) migrate.Impl {
	return migrate.Impl{Apply: func(
		ctx context.Context,
		env migrate.Env,
		cp *migrate.Checkpoints,
	) (
		migrate.Counts,
		error,
	) {
		return applyAll(ctx, env, cp, impls)
	}}
}

func applyAll(
	ctx context.Context,
	env migrate.Env,
	cp *migrate.Checkpoints,
	impls []migrate.Impl,
) (
	total migrate.Counts,
	err error,
) {
	total = migrate.Counts{}
	for _, impl := range impls {
		counts, applyErr := impl.Apply(ctx, env, cp)
		if applyErr != nil {
			return nil, applyErr
		}
		total.Add(counts)
	}
	return total, nil
}

type upgrade struct {
	home  home.Home
	want  migration.CorpusCounts
	world legacyWorld
	rig   *rig
}

func upgradeOf(
	t *testing.T,
	threads int,
) upgrade {
	t.Helper()
	root, want := generated(t, migration.CorpusSpec{Seed: corpusSeed, Threads: threads})
	h, err := home.At(root)
	require.NoError(t, err)
	return upgrade{home: h, want: want, world: readWorld(t, h), rig: newRig()}
}

func (u upgrade) run(
	t *testing.T,
) error {
	t.Helper()
	return u.runWithin(t.Context(), t)
}

func (u upgrade) runWithin(
	ctx context.Context,
	t *testing.T,
) error {
	t.Helper()
	sess, err := legacy.Begin(ctx, u.home, migrate.Options{Version: "v-test"})
	require.NoError(t, err)
	defer func() { require.NoError(t, sess.Close()) }()
	return sess.RunPreOpen(ctx, u.world.impls(u.rig))
}

func (u upgrade) reported(
	t *testing.T,
) (
	counts legacy.ReportCounts,
) {
	t.Helper()
	total := migrate.Counts{}
	for _, runs := range migratetest.Applied(t, u.home) {
		for _, step := range runs {
			total.Add(step)
		}
	}
	counts, err := legacy.ReportCountsOf(total, u.world.snapshot)
	require.NoError(t, err)
	return counts
}

func (u upgrade) keys() (
	keys []string,
) {
	for key := range u.rig.puts {
		keys = append(keys, strings.ReplaceAll(key, u.home.Root(), homeToken))
	}
	slices.Sort(keys)
	return keys
}

type tallies struct {
	Threads, Folders, Placements, Rehung, Skipped, Flattened int64
}

func (u upgrade) expected() tallies {
	return tallies{
		Threads:    int64(u.want.Threads),
		Folders:    int64(u.want.Folders + u.want.UserFolders),
		Placements: int64(u.want.Placements),
		Rehung:     int64(u.want.Rehung),
		Skipped:    int64(u.want.Skipped + u.want.DroppedOrphans),
		Flattened:  int64(u.want.Flattened),
	}
}

func talliesOf(
	c legacy.ReportCounts,
) tallies {
	return tallies{c.Threads, c.Folders, c.Placements, c.Rehung, c.Skipped, c.Flattened}
}

func TestMigration_CountsMatchBeforeAndAfter(t *testing.T) {
	u := upgradeOf(t, smallThreads)

	require.NoError(t, u.run(t))

	assert.Equal(t, u.expected(), talliesOf(u.reported(t)))
}

type fileMove struct {
	kind string
	to   string
	kept bool
}

func moveOf(
	rel string,
) (
	move fileMove,
	ok bool,
) {
	parts := strings.Split(filepath.ToSlash(rel), "/")
	switch {
	case len(parts) == 4 && parts[0] == chatsDir && parts[2] == attachmentsDir:
		return fileMove{kind: attachmentsDir, to: path.Join(threadsDir, parts[1], parts[2], parts[3]), kept: true}, true
	case len(parts) == 4 && parts[0] == chatsDir && parts[2] == relayDir:
		return fileMove{kind: relayDir, to: path.Join(threadsDir, parts[1], parts[2], parts[3])}, true
	case strings.HasSuffix(rel, bufferSuffix):
		chat, file := parts[len(parts)-3], parts[len(parts)-1]
		return fileMove{kind: terminalDir, to: path.Join(threadsDir, chat, terminalDir, file)}, true
	}
	return fileMove{}, false
}

func TestMigration_ThreadDataSurvivesTheMove(t *testing.T) {
	u := upgradeOf(t, smallThreads)
	before := digest(t, u.home.Root())

	require.NoError(t, u.run(t))

	after := digest(t, u.home.Root())
	seen := map[string]int{}
	for rel, sum := range before {
		move, ok := moveOf(rel)
		if !ok {
			continue
		}
		seen[move.kind]++
		assert.Equal(t, sum, after[move.to], "%s reads through %s", rel, move.to)
		assert.Equal(t, move.kept, after[rel] == sum, "%s kept=%v", rel, move.kept)
	}
	assert.Equal(t, map[string]int{
		attachmentsDir: u.want.Attachments,
		relayDir:       u.want.RelayFiles,
		terminalDir:    u.want.TerminalBuffers,
	}, seen)
}

func TestMigration_TranscriptsPointAtThreads(t *testing.T) {
	u := upgradeOf(t, smallThreads)

	require.NoError(t, u.run(t))

	agents := filepath.Join(u.home.Root(), "state", "store", "agents.db")
	refs := "SELECT COUNT(*) FROM chat_ledger WHERE INSTR(CAST(body AS TEXT), ?) > 0"
	assert.Zero(t, count(t, agents, refs, chatsDir+"/"))
	assert.Equal(t, u.want.Attachments, count(t, agents, refs, threadsDir+"/"))
}

func (r *rig) lockOverrides(
	t *testing.T,
) (
	locked int,
) {
	t.Helper()
	for _, key := range r.keys(handoffPrefix + handoffLocks) {
		var lock legacy.HandoffLock
		require.NoError(t, json.Unmarshal(r.values[strings.TrimPrefix(key, handoffPrefix)], &lock))
		if lock.LockOverride != nil && *lock.LockOverride {
			locked++
		}
	}
	return locked
}

func TestMigration_HandsOverWhatOwnersNeed(t *testing.T) {
	u := upgradeOf(t, smallThreads)

	require.NoError(t, u.run(t))

	assert.GreaterOrEqual(t, u.rig.lockOverrides(t), u.want.ImportLocked)
	assert.Len(t, u.rig.keys(handoffPrefix+handoffMoves), u.want.PendingBranchOuts)
	assert.Len(t, u.rig.keys("operation:failed:"), u.want.FailedOperations)
	assert.Len(t, u.rig.keys("drop-legacy"), 1)
}

func TestMigration_ResumesAfterAKillAtEachWrite(t *testing.T) {
	clean := upgradeOf(t, smallThreads)
	require.NoError(t, clean.run(t))
	cases := []struct {
		name string
		at   func(total int) int
	}{
		{"first write", func(int) int { return 1 }},
		{"second write", func(int) int { return 2 }},
		{"a quarter in", func(total int) int { return total / 4 }},
		{"halfway", func(total int) int { return total / 2 }},
		{"three quarters in", func(total int) int { return total - total/4 }},
		{"last write", func(total int) int { return total }},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			u := upgradeOf(t, smallThreads)
			u.rig.killAt = tt.at(clean.rig.seen)

			var halt *migrate.Halt
			require.ErrorAs(t, u.run(t), &halt)
			require.ErrorContains(t, halt, errKilled.Error())
			require.NoError(t, u.run(t))

			assert.Equal(t, clean.keys(), u.keys())
			assert.Empty(t, writtenTwice(u.rig))
		})
	}
}

func writtenTwice(
	r *rig,
) (
	keys []string,
) {
	for key, n := range r.puts {
		if n > 1 && !strings.HasPrefix(key, handoffPrefix) {
			keys = append(keys, key)
		}
	}
	return keys
}

func fileSum(
	t *testing.T,
	file string,
) [sha256.Size]byte {
	t.Helper()
	data, err := os.ReadFile(file)
	require.NoError(t, err)
	return sha256.Sum256(data)
}

func TestMigration_AFailingStepHaltsAndLeavesTheBackupUntouched(t *testing.T) {
	u := upgradeOf(t, smallThreads)
	u.rig.killAt = 10

	var halt *migrate.Halt
	require.ErrorAs(t, u.run(t), &halt)

	require.NotNil(t, halt.Step)
	require.NotEmpty(t, halt.Backup)
	held := fileSum(t, halt.Backup)
	require.NoError(t, u.run(t))
	assert.Equal(t, held, fileSum(t, halt.Backup))
}

func TestMigration_TheBackupRestoresTheHome(t *testing.T) {
	u := upgradeOf(t, smallThreads)
	before := digest(t, u.home.Root())
	require.NoError(t, u.run(t))
	archives, err := filepath.Glob(filepath.Join(u.home.Root(), "migrate", "backups", "*.tar.gz"))
	require.NoError(t, err)
	require.Len(t, archives, 1)

	require.NoError(t, os.RemoveAll(filepath.Join(u.home.Root(), "state")))
	out, err := exec.CommandContext(t.Context(), "tar", "-xzf", archives[0], "-C", u.home.Root()).CombinedOutput()
	require.NoError(t, err, string(out))

	after := digest(t, u.home.Root())
	for rel, sum := range before {
		assert.Equal(t, sum, after[rel], rel)
	}
}

func budget() time.Duration {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return migrationBudget
	}
	for _, setting := range info.Settings {
		if setting.Key == "-race" && setting.Value == "true" {
			return migrationBudget * raceSlowdown
		}
	}
	return migrationBudget
}

func TestMigration_TenThousandThreadsWithinTheBudget(t *testing.T) {
	u := upgradeOf(t, bigThreads)
	ctx, cancel := context.WithTimeout(t.Context(), budget())
	defer cancel()

	started := time.Now()
	require.NoError(t, u.runWithin(ctx, t))

	assert.Less(t, time.Since(started), budget(), "%d threads", bigThreads)
	assert.Equal(t, u.expected(), talliesOf(u.reported(t)))
}
