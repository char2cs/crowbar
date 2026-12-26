package retirelegacy

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/location"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/change"
	"github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

const keptNote = "kept "

const retireSubject = "legacy files the chat ledger and the project trees replaced"

const retireScope = "retire-legacy"

const chatsDir = "chats"

const markersDir = "upgrades"

const binDir = "bin"

const binFile = "crowbar"

func retiredLogs() (
	names []string,
) {
	return []string{
		"agent_activity", "agent_activity_snapshots", "agent_runner", "agent_runner_snapshots", "node", "node_snapshots",
	}
}

func Impl(
	ledger Ledger,
) (
	impl apply.Routine,
) {
	return apply.Routine{Apply: func(
		ctx context.Context,
		env migratestep.Env,
		cp *savepoint.Checkpoints,
	) (
		tally.Counts,
		error,
	) {
		return applyRetire(ctx, ledger, env, cp)
	}}
}

func Plan(
	ledger Ledger,
) func(context.Context, migratestep.Env) (change.Plan, error) {
	return func(
		_ context.Context,
		env migratestep.Env,
	) (
		plan change.Plan,
		err error,
	) {
		files, err := retirable(ledger, env, func(
			key string,
		) (
			tally.Note,
			bool,
		) {
			note, ok := env.Notes[key]
			return note, ok
		})
		if err != nil || len(files) == 0 {
			return change.Plan{}, err
		}
		return change.Plan{Actions: []change.Action{{
			Kind: change.Delete, Subject: retireSubject, Count: int64(len(files)),
		}}}, nil
	}
}

func applyRetire(
	ctx context.Context,
	ledger Ledger,
	env migratestep.Env,
	cp *savepoint.Checkpoints,
) (
	counts tally.Counts,
	err error,
) {
	files, err := retirable(ledger, env, cp.Noted)
	if err != nil || len(files) == 0 {
		return nil, err
	}
	same, err := backedUp(env, files)
	if err != nil {
		return nil, err
	}
	held := func(
		rel string,
	) (
		inBackup bool,
	) {
		return same[rel]
	}
	counts = tally.Counts{}
	for _, file := range files {
		if err := retireOne(ctx, env, cp, file, held, counts); err != nil {
			return counts, err
		}
	}
	env.Log.InfoContext(ctx, retireScope+": deleted the legacy files", "counts", counts)
	return counts, pruneEmptyDirs(env.Home)
}

func retireOne(
	ctx context.Context,
	env migratestep.Env,
	cp *savepoint.Checkpoints,
	file retireFile,
	held func(rel string) bool,
	counts tally.Counts,
) (
	err error,
) {
	if file.verify && !held(file.rel) {
		env.Log.WarnContext(ctx, retireScope+": kept a legacy file the backup does not hold as it is", "file", file.rel)
		if err := cp.Note(file.rel, tally.Note{Detail: file.stamp}); err != nil {
			return err
		}
		counts["kept_files"]++
		return nil
	}
	size, err := remove(env.Home, file.rel)
	if err != nil {
		return err
	}
	counts["deleted_files"]++
	counts["deleted_bytes"] += size
	return nil
}

func retirable(
	ledger Ledger,
	env migratestep.Env,
	noted func(key string) (tally.Note, bool),
) (
	files []retireFile,
	err error,
) {
	settled := ledger.Settled(env.History.Marks(ledger.Step), env.History.Notes(ledger.Step))
	if !env.History.CompletedAt(ledger.Layout) || !settled {
		return nil, nil
	}
	files, err = retireFiles(env.Home)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(files, func(file retireFile) bool {
		note, ok := noted(file.rel)
		return ok && note.Detail == file.stamp
	}), nil
}

func retireFiles(
	h home.Home,
) (
	files []retireFile,
	err error,
) {
	paths := logPaths(h)
	trees, err := filepath.Glob(filepath.Join(h.Root(), chatsDir, "*", chatdb.PromptsDir))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", retireScope, err)
	}
	trees = append(trees, filepath.Join(h.State(), markersDir))
	underTrees, err := filesUnder(trees)
	if err != nil {
		return nil, err
	}
	paths = append(paths, underTrees...)
	paths = append(paths, filepath.Join(h.Root(), binDir, binFile))
	return describe(h, paths)
}

func logPaths(
	h home.Home,
) (
	paths []string,
) {
	for _, dir := range []string{h.Events(), h.Store()} {
		paths = append(paths, logPathsIn(dir)...)
	}
	return paths
}

func logPathsIn(
	dir string,
) (
	paths []string,
) {
	for _, name := range retiredLogs() {
		for _, suffix := range []string{"", location.WalSuffix, location.ShmSuffix} {
			paths = append(paths, filepath.Join(dir, name+".db"+suffix))
		}
	}
	return paths
}

func filesUnder(
	trees []string,
) (
	files []string,
	err error,
) {
	for _, tree := range trees {
		found, err := regularFilesIn(tree)
		if err != nil {
			return nil, err
		}
		files = append(files, found...)
	}
	return files, nil
}

func regularFilesIn(
	tree string,
) (
	files []string,
	err error,
) {
	err = filepath.WalkDir(tree, func(
		path string,
		entry fs.DirEntry,
		err error,
	) error {
		if errors.Is(err, fs.ErrNotExist) && path == tree {
			return filepath.SkipDir
		}
		if err == nil && entry.Type().IsRegular() {
			files = append(files, path)
		}
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", retireScope, err)
	}
	return files, nil
}

func describe(
	h home.Home,
	paths []string,
) (
	files []retireFile,
	err error,
) {
	for _, path := range paths {
		info, err := os.Lstat(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", retireScope, err)
		}
		rel, err := filepath.Rel(h.Root(), path)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", retireScope, err)
		}
		files = append(files, retireFileOf(filepath.ToSlash(rel), info))
	}
	return files, nil
}

func retireFileOf(
	rel string,
	info fs.FileInfo,
) (
	file retireFile,
) {
	emptyWal := strings.HasSuffix(rel, location.WalSuffix) && info.Size() == 0
	spare := strings.HasSuffix(rel, location.ShmSuffix) || emptyWal || rel == binDir+"/"+binFile
	return retireFile{
		rel:    rel,
		verify: !spare,
		stamp:  keptNote + strconv.FormatInt(info.Size(), 10) + " " + strconv.FormatInt(info.ModTime().UnixNano(), 10),
	}
}

func backedUp(
	env migratestep.Env,
	files []retireFile,
) (
	same map[string]bool,
	err error,
) {
	backup, err := env.History.Backup()
	if err != nil || backup == "" {
		return map[string]bool{}, err
	}
	var rels []string
	for _, file := range files {
		if file.verify {
			rels = append(rels, file.rel)
		}
	}
	return migrate.SameInBackup(backup, env.Home.Root(), rels)
}

func remove(
	h home.Home,
	rel string,
) (
	size int64,
	err error,
) {
	path := filepath.Join(h.Root(), filepath.FromSlash(rel))
	info, err := os.Lstat(path)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", retireScope, err)
	}
	if err := os.Remove(path); err != nil {
		return 0, fmt.Errorf("%s: %w", retireScope, err)
	}
	return info.Size(), nil
}

func pruneEmptyDirs(
	h home.Home,
) (
	err error,
) {
	journals, err := filepath.Glob(filepath.Join(h.Root(), chatsDir, "*", chatdb.PromptsDir))
	if err != nil {
		return fmt.Errorf("%s: %w", retireScope, err)
	}
	var dirs []string
	for _, journal := range journals {
		dirs = append(dirs, filepath.Dir(journal))
	}
	dirs = append(dirs, filepath.Join(h.Root(), chatsDir), filepath.Join(h.State(), markersDir), filepath.Join(h.Root(), binDir))
	for _, dir := range dirs {
		if err := removeEmptyTree(dir); err != nil {
			return err
		}
	}
	return nil
}

func removeEmptyTree(
	dir string,
) (
	err error,
) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("%s: %w", retireScope, err)
	}
	if err := removeEmptySubtrees(dir, entries); err != nil {
		return err
	}
	left, err := os.ReadDir(dir)
	if err != nil || len(left) > 0 {
		return err
	}
	if err := os.Remove(dir); err != nil {
		return fmt.Errorf("%s: %w", retireScope, err)
	}
	return nil
}

func removeEmptySubtrees(
	dir string,
	entries []fs.DirEntry,
) (
	err error,
) {
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if err := removeEmptyTree(filepath.Join(dir, entry.Name())); err != nil {
			return err
		}
	}
	return nil
}
