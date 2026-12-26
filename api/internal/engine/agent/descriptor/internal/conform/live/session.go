package live

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/process"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/providerport"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/inject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
)

const (
	scratchPattern = "cbconf"
	workDirName    = "work"
	homeDirName    = "home"
	liveDirPerm    = 0o750
	conformanceID  = "conformance"
)

type Session struct {
	opts       Options
	descriptor *spec.Descriptor
	runtime    providerport.Runtime
	home       string
	cwd        string
	scratch    string
	hooks      recorder
}

func New(
	ctx context.Context,
	factory providerport.Factory,
	descriptor *spec.Descriptor,
	opts Options,
) (
	session *Session,
	err error,
) {
	scratch, err := os.MkdirTemp("", scratchPattern)
	if err != nil {
		return nil, fmt.Errorf("scratch dir: %w", err)
	}
	session = &Session{opts: opts, descriptor: descriptor, scratch: scratch, home: filepath.Join(scratch, homeDirName)}
	if err = session.prepare(ctx); err != nil {
		session.Close(ctx)
		return nil, err
	}
	session.runtime, err = factory.Runtime(ctx, descriptor)
	if err != nil {
		session.Close(ctx)
		return nil, fmt.Errorf("load descriptor: %w", err)
	}
	return session, nil
}

func (l *Session) prepare(ctx context.Context) error {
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

func (l *Session) prepareCwd() error {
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

func (l *Session) Close(ctx context.Context) {
	l.hooks.close(ctx)
	if err := os.RemoveAll(l.scratch); err != nil {
		slog.WarnContext(ctx, "conform: remove the scratch dir", "dir", l.scratch, "err", err)
	}
}

func (l *Session) TemplateCtx(tmp string) template.Values {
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

func (l *Session) TmpDir(name string) (
	string,
	error,
) {
	dir := filepath.Join(l.scratch, name)
	if err := os.MkdirAll(dir, liveDirPerm); err != nil {
		return "", fmt.Errorf("tmp dir: %w", err)
	}
	return dir, nil
}

func (l *Session) Spawn(
	ctx context.Context,
	tmp string,
	steps []inject.Step,
) (
	*process.Term,
	error,
) {
	plan, err := l.runtime.Spawner.SpawnPlan(l.TemplateCtx(tmp), l.opts.Env, steps)
	if err != nil {
		return nil, fmt.Errorf("spawn plan: %w", err)
	}
	return process.StartTerm(ctx, append([]string{plan.Executable}, plan.Argv...), plan.Env, l.cwd)
}

func (l *Session) Options() Options {
	return l.opts
}

func (l *Session) Descriptor() *spec.Descriptor {
	return l.descriptor
}

func (l *Session) Runtime() providerport.Runtime {
	return l.runtime
}

func (l *Session) Cwd() string {
	return l.cwd
}

func (l *Session) Scratch() string {
	return l.scratch
}

func (l *Session) HookRecords() []HookRecord {
	return l.hooks.records()
}

func (l *Session) HasHook(event string) bool {
	return l.hooks.has(event)
}
