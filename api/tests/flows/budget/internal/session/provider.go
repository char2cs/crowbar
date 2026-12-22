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
	EchoPrefix   = "you said: "
	scriptMode   = 0o600
	providerRoot = "provider"
)

var ErrNoStamp = errors.New("budget: a provider record has no time")

type Provider struct {
	claude string
}

func NewSpec(
	ctx context.Context,
	binary daemon.Binary,
	fakes string,
	dir string,
) (
	spec engine.Spec,
	provider Provider,
	err error,
) {
	home, err := sandbox.NewHome(ctx, dir, binary.Path)
	if err != nil {
		return engine.Spec{}, Provider{}, fmt.Errorf("new spec: %w", err)
	}
	root := filepath.Join(dir, providerRoot)
	provider = Provider{claude: filepath.Join(root, claudeDir)}
	if err = os.MkdirAll(provider.claude, sandbox.DirMode); err != nil {
		return engine.Spec{}, Provider{}, fmt.Errorf("new spec: %w", err)
	}
	script := filepath.Join(root, scriptName)
	if err = os.WriteFile(script, []byte(scriptBody), scriptMode); err != nil {
		return engine.Spec{}, Provider{}, fmt.Errorf("new spec: %w", err)
	}
	spec = engine.Spec{
		Binary:   binary,
		Home:     home,
		Env:      map[string]string{fake.EnvScript: script, sandbox.EnvClaudeConfig: provider.claude},
		Version:  daemon.V1,
		Timeouts: engine.DefaultTimeouts(),
		Fakes:    fakes,
	}
	return spec, provider, nil
}

func (p Provider) Launched(
	needle string,
) (
	at time.Time,
	found bool,
	err error,
) {
	return p.recorded(launchesDir, needle)
}

func (p Provider) Received(
	needle string,
) (
	at time.Time,
	found bool,
	err error,
) {
	at, found, err = p.recorded(inputsDir, needle)
	if found || err != nil {
		return at, found, err
	}
	return p.recorded(launchesDir, needle)
}

func (p Provider) recorded(
	kind string,
	needle string,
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
		if at, found, err = stampOf(string(written), needle); found || err != nil {
			return at, found, err
		}
	}
	return time.Time{}, false, nil
}

func stampOf(
	written string,
	needle string,
) (
	at time.Time,
	found bool,
	err error,
) {
	_, after, holds := strings.Cut(written, needle)
	if !holds {
		return time.Time{}, false, nil
	}
	_, stamped, holds := strings.Cut(after, "\n"+stampPrefix)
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
