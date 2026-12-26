package gitlink

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/domain/filechange"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/follow"
)

type Proc struct {
	Tree
	head watch.Proc
	path string
}

func NewProc(
	tree Tree,
	headPath string,
	emit func(change filechange.Type),
) *Proc {
	return &Proc{Tree: tree, head: follow.NewFile(headPath, emit), path: headPath}
}

func (p *Proc) Start(
	ctx context.Context,
) error {
	if err := p.Tree.Start(ctx); err != nil {
		return err
	}
	if err := p.head.Start(ctx); err != nil {
		slog.WarnContext(ctx, "watch: follow git head", "path", p.path, "err", err)
	}
	return nil
}

func (p *Proc) Stop() {
	p.head.Stop()
	p.Tree.Stop()
}
