package watch

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/domain/document"
	"github.com/char2cs/crowbar/api/internal/domain/filechange"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/owner"
)

type Host struct {
	build      func(path string, emit func(change filechange.Type)) Proc
	dispatcher Dispatcher
	owner      *owner.Owner[map[string]*hostWatch]
}

func NewHost(
	root context.Context,
	dispatcher Dispatcher,
	build func(
		path string,
		emit func(change filechange.Type),
	) Proc,
) *Host {
	return &Host{
		build:      build,
		dispatcher: dispatcher,
		owner:      owner.New(root, "workbench.file.watch.host", make(map[string]*hostWatch), stopAll),
	}
}

func (m *Host) Watch(
	path string,
) error {
	var startErr error
	err := m.owner.Submit(func(
		ctx context.Context,
		watches map[string]*hostWatch,
	) {
		hw := &hostWatch{}
		hw.current.Store(true)
		hw.proc = m.build(path, m.emitter(ctx, path, hw))
		if previous, ok := watches[path]; ok {
			previous.stop()
		}
		watches[path] = hw
		startErr = hw.proc.Start(ctx)
		if startErr != nil {
			hw.current.Store(false)
			delete(watches, path)
		}
	})
	if err != nil {
		return err
	}
	if startErr == nil {
		return nil
	}
	slog.Warn("watch: host document", "path", path, "err", startErr)
	if errors.Is(startErr, owner.ErrWatchLimit) {
		return &problem.Error{Code: problem.WatchLimit, Message: "watch: host document", Err: startErr}
	}
	return fmt.Errorf("watch: host document: %w", startErr)
}

func (m *Host) Unwatch(
	path string,
) {
	err := m.owner.Submit(func(
		_ context.Context,
		watches map[string]*hostWatch,
	) {
		if hw, ok := watches[path]; ok {
			delete(watches, path)
			hw.stop()
		}
	})
	if err != nil {
		slog.Debug("watch: unwatch dropped", "path", path, "err", err)
	}
}

func (m *Host) Close() {
	m.owner.Close()
}

func (m *Host) emitter(
	ctx context.Context,
	path string,
	hw *hostWatch,
) func(filechange.Type) {
	return func(change filechange.Type) {
		if !hw.current.Load() {
			return
		}
		m.dispatcher.OnFileChange(ctx, filechange.Event{
			Type:      change,
			Authority: document.AuthorityHost,
			Path:      path,
		})
	}
}

func stopAll(
	watches map[string]*hostWatch,
) {
	for _, hw := range watches {
		hw.stop()
	}
}
