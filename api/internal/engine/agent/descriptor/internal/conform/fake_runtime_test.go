package conform_test

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/providerport"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/coerce"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/inject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/provider"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
)

type Factory struct{}

func (Factory) Runtime(
	_ context.Context,
	descriptor *spec.Descriptor,
) (
	providerport.Runtime,
	error,
) {
	fake := &fakeRuntime{descriptor: descriptor}
	return providerport.Runtime{
		Spawner: fake, Screens: fake, Hooks: fake, Resumes: fake, Argv: fake, Serving: fake, Versions: fake,
	}, nil
}

type fakeRuntime struct {
	descriptor *spec.Descriptor
}

func (f *fakeRuntime) SpawnPlan(
	templates template.Values,
	baseEnv []string,
	extra []inject.Step,
) (
	*spawn.Plan,
	error,
) {
	argv := slices.Clone(f.descriptor.Spawn.Args)
	executable, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("executable: %w", err)
	}
	for _, event := range []string{"session_start", "user_prompt", "turn_stop"} {
		post := fmt.Sprintf("'%s' %s '%s/%s'", executable, postFlag, templates.HookBase, event)
		argv = append(argv, hookFlag, event+"="+post)
	}
	for _, step := range extra {
		argv = append(argv, coerce.ArgString(step.Args["positional"]))
	}
	return &spawn.Plan{Executable: f.descriptor.Spawn.Cmd, Argv: argv, Env: baseEnv, Cwd: templates.Cwd}, nil
}

func (f *fakeRuntime) MatchTerminalPrompt(screen string) (
	provider.TerminalPrompt,
	bool,
) {
	for _, prompt := range f.descriptor.TerminalPrompts {
		if strings.Contains(screen, prompt.Needle) {
			return provider.TerminalPrompt{Kind: prompt.Kind, Needle: prompt.Needle}, true
		}
	}
	return provider.TerminalPrompt{}, false
}

func (f *fakeRuntime) ParseHook(
	_ string,
	payload []byte,
) error {
	var fields map[string]any
	if err := json.Unmarshal(payload, &fields); err != nil {
		return fmt.Errorf("payload: %w", err)
	}
	if _, ok := fields["session_id"]; !ok {
		return errors.New("payload has no session_id")
	}
	return nil
}

func (f *fakeRuntime) ParseTelemetry(
	_ []byte,
	_ time.Time,
) error {
	return nil
}

func (f *fakeRuntime) ResumeArg() (
	string,
	bool,
) {
	resume := f.descriptor.Session.Resume
	if resume == nil {
		return "", false
	}
	return resume.Arg, true
}

func (f *fakeRuntime) RefusedResume(
	exitCode int,
	screen string,
) (
	string,
	bool,
) {
	refused := f.descriptor.Session.Refused
	for _, needle := range refused.Needles {
		if exitCode == refused.ExitCode && strings.Contains(screen, needle) {
			return needle, true
		}
	}
	return "", false
}

func (f *fakeRuntime) APIDialed() bool {
	return len(f.descriptor.Runtime.API.Connect) > 0
}

func (f *fakeRuntime) APIServeArgv(template.Values) (
	[]string,
	bool,
) {
	serve := f.descriptor.Runtime.API.Serve
	return serve, len(serve) > 0
}

func (f *fakeRuntime) OpenServe(
	ctx context.Context,
	command *exec.Cmd,
) (
	io.Closer,
	error,
) {
	childIn, in, err := os.Pipe()
	if err != nil {
		return nil, fmt.Errorf("stdin pipe: %w", err)
	}
	out, childOut, err := os.Pipe()
	if err != nil {
		return nil, fmt.Errorf("stdout pipe: %w", err)
	}
	command.Stdin, command.Stdout = childIn, childOut
	pipes := pipeCloser{in, out}
	if err := command.Start(); err != nil {
		return nil, errors.Join(fmt.Errorf("start serve: %w", err), pipes.Close(), childIn.Close(), childOut.Close())
	}
	if err := errors.Join(childIn.Close(), childOut.Close()); err != nil {
		return nil, errors.Join(err, pipes.Close())
	}
	answered := make(chan error, 1)
	go func() { answered <- initialize(in, out) }()
	select {
	case err := <-answered:
		if err != nil {
			return nil, errors.Join(err, pipes.Close())
		}
		return pipes, nil
	case <-ctx.Done():
		return nil, errors.Join(ctx.Err(), pipes.Close())
	}
}

func (f *fakeRuntime) OpenEndpoint(
	ctx context.Context,
	_ template.Values,
) (
	io.Closer,
	error,
) {
	connect := f.descriptor.Runtime.API.Connect
	if err := exec.CommandContext(ctx, connect[0], connect[1:]...).Run(); err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}
	return pipeCloser{}, nil
}

func (f *fakeRuntime) CheckVersion(actual string) error {
	declared := f.descriptor.ProtocolVersion
	if declared != nil && versionBelow(actual, declared.Min) {
		return fmt.Errorf("version %s is below %s", actual, declared.Min)
	}
	return nil
}

type pipeCloser []*os.File

func (p pipeCloser) Close() (failure error) {
	for _, file := range p {
		if err := file.Close(); err != nil && !errors.Is(err, os.ErrClosed) {
			failure = errors.Join(failure, err)
		}
	}
	return failure
}

func initialize(
	in io.Writer,
	out io.Reader,
) error {
	if _, err := io.WriteString(in, `{"jsonrpc":"2.0","id":1,"method":"initialize"}`+"\n"); err != nil {
		return fmt.Errorf("write: %w", err)
	}
	line, err := bufio.NewReader(out).ReadBytes('\n')
	if err != nil {
		return fmt.Errorf("read: %w", err)
	}
	var reply struct {
		Error json.RawMessage `json:"error"`
	}
	if err := json.Unmarshal(line, &reply); err != nil || reply.Error != nil {
		return errors.New("initialize refused")
	}
	return nil
}

func versionBelow(
	actual string,
	minimum string,
) bool {
	if minimum == "" {
		return false
	}
	for index := range 3 {
		have, want := part(actual, index), part(minimum, index)
		if have != want {
			return have < want
		}
	}
	return false
}

func part(
	version string,
	index int,
) int {
	fields := strings.Split(version, ".")
	if index >= len(fields) {
		return 0
	}
	number, _ := strconv.Atoi(fields[index])
	return number
}
