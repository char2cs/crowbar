package session

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/fake"
)

const (
	scriptName   = "budget.yaml"
	scriptBody   = "description: repeats every prompt\nsteps:\n  - do: echo\n    prefix: \"" + EchoPrefix + "\"\n"
	claudeDir    = "claude-home"
	launchesDir  = "fake-claude-launches"
	inputsDir    = "fake-claude-inputs"
	stampPrefix  = "at: "
	readyPrefix  = "ready: "
	EchoPrefix   = "you said: "
	scriptMode   = 0o600
	providerRoot = "provider"
)

var ErrNoStamp = errors.New("budget: a provider record has no time")

type Provider interface {
	Launched(
		needle string,
	) (
		time.Time,
		bool,
		error,
	)
	Received(
		needle string,
	) (
		time.Time,
		time.Duration,
		bool,
		error,
	)
}

type provider struct {
	claude string
}

func NewSpec(
	ctx context.Context,
	binary daemon.Binary,
	fakes string,
	dir string,
) (
	spec engine.Spec,
	reached Provider,
	err error,
) {
	home, err := sandbox.NewHome(ctx, dir, binary.Path)
	if err != nil {
		return engine.Spec{}, nil, fmt.Errorf("new spec: %w", err)
	}
	root := filepath.Join(dir, providerRoot)
	made := provider{claude: filepath.Join(root, claudeDir)}
	if err = os.MkdirAll(made.claude, sandbox.DirMode); err != nil {
		return engine.Spec{}, nil, fmt.Errorf("new spec: %w", err)
	}
	script := filepath.Join(root, scriptName)
	if err = os.WriteFile(script, []byte(scriptBody), scriptMode); err != nil {
		return engine.Spec{}, nil, fmt.Errorf("new spec: %w", err)
	}
	spec = engine.Spec{
		Binary:   binary,
		Home:     home,
		Env:      map[string]string{fake.EnvScript: script, sandbox.EnvClaudeConfig: made.claude},
		Version:  daemon.V1,
		Timeouts: engine.DefaultTimeouts(),
		Fakes:    fakes,
	}
	return spec, made, nil
}

func (p provider) Launched(
	needle string,
) (
	at time.Time,
	found bool,
	err error,
) {
	return p.recorded(launchesDir, needle, stampPrefix)
}

func (p provider) Received(
	needle string,
) (
	at time.Time,
	startup time.Duration,
	found bool,
	err error,
) {
	typed, found, err := p.recorded(inputsDir, needle, stampPrefix)
	if found || err != nil {
		return typed, 0, found, err
	}
	launched, found, err := p.Launched(needle)
	if !found || err != nil {
		return time.Time{}, 0, false, err
	}
	ready, found, err := p.recorded(launchesDir, needle, readyPrefix)
	if !found || err != nil {
		return time.Time{}, 0, false, err
	}
	return ready, ready.Sub(launched), true, nil
}

func (p provider) recorded(
	kind string,
	needle string,
	prefix string,
) (
	at time.Time,
	found bool,
	err error,
) {
	names, err := filepath.Glob(filepath.Join(p.claude, kind, "*"))
	if err != nil {
		return time.Time{}, false, fmt.Errorf("read %s: %w", kind, err)
	}
	for _, name := range names {
		written, readErr := os.ReadFile(filepath.Clean(name))
		if errors.Is(readErr, fs.ErrNotExist) {
			continue
		}
		if readErr != nil {
			return time.Time{}, false, fmt.Errorf("read %s: %w", kind, readErr)
		}
		if at, found, err = stampOf(string(written), needle, prefix); found || err != nil {
			return at, found, err
		}
	}
	return time.Time{}, false, nil
}

func stampOf(
	written string,
	needle string,
	prefix string,
) (
	at time.Time,
	found bool,
	err error,
) {
	_, after, holds := strings.Cut(written, needle)
	if !holds {
		return time.Time{}, false, nil
	}
	_, stamped, holds := strings.Cut(after, "\n"+prefix)
	line, _, complete := strings.Cut(stamped, "\n")
	incomplete := !holds || !complete
	if incomplete {
		return time.Time{}, false, nil
	}
	nanos, err := strconv.ParseInt(line, 10, 64)
	if err != nil {
		return time.Time{}, false, fmt.Errorf("%q: %w", line, errors.Join(ErrNoStamp, err))
	}
	return time.Unix(0, nanos), true, nil
}
