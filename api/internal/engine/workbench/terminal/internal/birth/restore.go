package birth

import (
	"context"
	"fmt"
	"os"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/entry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/persist"
)

const restoreHomeNotice = "\r\n[crowbar] previous directory unavailable; restored in %s\r\n"

func (b *Birth) Restore(
	ctx context.Context,
	ent *entry.Entry,
) (
	effects []func(),
	err error,
) {
	if err := b.reaps.Admit(); err != nil {
		return nil, fmt.Errorf("terminal: restore: %w", err)
	}
	cwd, notice := resolveRestoreCWD(ent.CWD)
	s, err := b.respawnShell(ctx, ent, cwd, notice)
	if err != nil {
		b.reaps.Abandon()
		return b.life.End(ctx, ent, entry.Removed, lifecycle.NoExitCode), fmt.Errorf("terminal: restore: spawn: %w", err)
	}
	ent.State = entry.Live
	ent.Sess.Store(s)
	ent.CWD = cwd
	ent.Blob = nil
	b.life.Watch(ctx, ent, s)
	b.reaps.Settle()
	b.store.SaveMeta(ctx, ent, persist.RowDetached)
	return nil, nil
}

func resolveRestoreCWD(
	cwd string,
) (
	resolved string,
	notice []byte,
) {
	if dirExists(cwd) {
		return cwd, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		home = ""
	}
	return home, fmt.Appendf(nil, restoreHomeNotice, home)
}

func dirExists(
	path string,
) bool {
	if path == "" {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
