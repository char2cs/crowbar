package conform

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

const (
	scratchPattern = "cbconf"
	workDirName    = "work"
	homeDirName    = "home"
	liveDirPerm    = 0o750
	conformanceID  = "conformance"
)

type live struct {
	opts       LiveOptions
	descriptor *spec.Descriptor
	runtime    Runtime
	home       string
	cwd        string
	scratch    string
	hooks      recorder
}

func newLive(
	ctx context.Context,
	factory RuntimeFactory,
	descriptor *spec.Descriptor,
	opts LiveOptions,
) (
	session *live,
	err error,
) {
	scratch, err := os.MkdirTemp("", scratchPattern)
	if err != nil {
		return nil, fmt.Errorf("scratch dir: %w", err)
	}
	session = &live{opts: opts, descriptor: descriptor, scratch: scratch, home: filepath.Join(scratch, homeDirName)}
	if err = session.prepare(ctx); err != nil {
		session.close(ctx)
		return nil, err
	}
	session.runtime, err = factory.Runtime(ctx, descriptor)
	if err != nil {
		session.close(ctx)
		return nil, fmt.Errorf("load descriptor: %w", err)
	}
	return session, nil
}

func (l *live) prepare(ctx context.Context) error {
	if err := os.MkdirAll(l.home, liveDirPerm); err != nil {
		return fmt.Errorf("home: %w", err)
	}
	if err := l.prepareCwd(); err != nil {
		return err
	}
	hooks, err := newRecorder(ctx, l.scratch)
	if err != nil {
		return err
	}
	l.hooks = hooks
	return nil
}

func (l *live) prepareCwd() error {
	l.cwd = l.opts.Cwd
	if l.cwd != "" {
		return nil
	}
	l.cwd = filepath.Join(l.scratch, workDirName)
	if err := os.MkdirAll(l.cwd, liveDirPerm); err != nil {
		return fmt.Errorf("work dir: %w", err)
	}
	return nil
}

func (l *live) close(ctx context.Context) {
	l.hooks.close(ctx)
	if err := os.RemoveAll(l.scratch); err != nil {
		slog.WarnContext(ctx, "conform: remove the scratch dir", "dir", l.scratch, "err", err)
	}
}

func (l *live) templateCtx(tmp string) template.Values {
	return template.Values{
		Tmp:         tmp,
		Cwd:         l.cwd,
		CrowbarBin:  l.hooks.path,
		HookBase:    l.hooks.url,
		CrowbarHome: l.home,
		Segid:       conformanceID,
		Provider:    l.descriptor.ID,
		ProjectID:   conformanceID,
		ChatID:      conformanceID,
		RunnerToken: conformanceID,
	}
}

func (l *live) tmpDir(name string) (
	string,
	error,
) {
	dir := filepath.Join(l.scratch, name)
	if err := os.MkdirAll(dir, liveDirPerm); err != nil {
		return "", fmt.Errorf("tmp dir: %w", err)
	}
	return dir, nil
}

func (l *live) spawn(
	ctx context.Context,
	tmp string,
	steps []spec.InjectStep,
) (
	*term,
	error,
) {
	plan, err := l.runtime.Spawner.SpawnPlan(l.templateCtx(tmp), l.opts.Env, steps)
	if err != nil {
		return nil, fmt.Errorf("spawn plan: %w", err)
	}
	return startTerm(ctx, append([]string{plan.Executable}, plan.Argv...), plan.Env, l.cwd)
}
