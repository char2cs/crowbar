package conform_test

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/provider"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/core/svgicon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/testutil/peer"
)

const (
	scriptEnv  = "FAKECLI_SCRIPT"
	homeEnv    = "FAKECLI_HOME"
	fakeUserID = "11111111-2222-4333-8444-555555555555"
	postFlag   = "--post"
)

func TestMain(m *testing.M) {
	if script := os.Getenv(scriptEnv); script != "" {
		os.Exit(runFake(script, os.Args[1:]))
	}
	os.Exit(m.Run())
}

type transcript struct {
	Version string `yaml:"version"`
	Help    string `yaml:"help"`
	Boot    struct {
		Screen   string   `yaml:"screen"`
		ExitCode *int     `yaml:"exit_code"`
		Hooks    []string `yaml:"hooks"`
		Modal    bool     `yaml:"modal"`
	} `yaml:"boot"`
	Turn struct {
		Hooks        []string `yaml:"hooks"`
		WriteSession bool     `yaml:"write_session"`
	} `yaml:"turn"`
	UnknownResume string            `yaml:"unknown_resume"`
	Serve         string            `yaml:"serve"`
	Payloads      map[string]string `yaml:"payloads"`
}

func defaultPayload(event string) string {
	switch event {
	case "session_start":
		return `{"session_id":"{session}"}`
	case "user_prompt":
		return `{"session_id":"{session}","prompt":"{prompt}"}`
	case "turn_stop":
		return `{"session_id":"{session}","last_assistant_message":"ok"}`
	}
	return ""
}

func runFake(
	script string,
	args []string,
) int {
	if len(args) == 2 && args[0] == postFlag {
		return postStdin(args[1])
	}
	raw, err := os.ReadFile(script)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	var played transcript
	if err := yaml.Unmarshal(raw, &played); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	switch {
	case slices.Contains(args, "--version"):
		say(played.Version + "\n")
		return 0
	case slices.Contains(args, "--help"):
		say(played.Help + "\n")
		return 0
	case len(args) > 0 && args[0] == "app-server":
		return fakeServe(played)
	}
	return fakeTUI(played, args)
}

func postStdin(url string) int {
	payload, err := io.ReadAll(os.Stdin)
	if err != nil {
		return 1
	}
	request, err := http.NewRequestWithContext(context.Background(), http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return 1
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return 1
	}
	if err := response.Body.Close(); err != nil {
		return 1
	}
	return 0
}

func fakeTUI(
	played transcript,
	args []string,
) int {
	hooks := hookCommands(args)
	session := fakeUserID
	say(played.Boot.Screen)
	if played.Boot.Modal {
		waitForKill()
	}
	if id := argAfter(args, "--resume"); id != "" {
		if !resumable(played, id) {
			return 1
		}
		session = id
	}
	if played.Boot.ExitCode != nil {
		return *played.Boot.ExitCode
	}
	for _, event := range played.Boot.Hooks {
		fireHook(played, hooks, event, session, "")
	}
	lines := bufio.NewScanner(os.Stdin)
	for lines.Scan() {
		prompt := strings.TrimSpace(lines.Text())
		if prompt != "" {
			runTurn(played, hooks, session, prompt)
		}
	}
	waitForKill()
	return 0
}

func runTurn(
	played transcript,
	hooks map[string]string,
	session string,
	prompt string,
) {
	if played.Turn.WriteSession {
		_ = os.MkdirAll(filepath.Dir(sessionFile(session)), 0o750)
		_ = os.WriteFile(sessionFile(session), []byte("{}\n"), 0o600)
	}
	for _, event := range played.Turn.Hooks {
		fireHook(played, hooks, event, session, prompt)
	}
}

func resumable(
	played transcript,
	id string,
) bool {
	if _, err := os.Stat(sessionFile(id)); err == nil {
		return true
	}
	if played.UnknownResume == "hang" {
		waitForKill()
	}
	if played.UnknownResume == "silent" {
		return false
	}
	say("No conversation found with session ID: " + id + "\n")
	return false
}

func say(text string) {
	_, _ = os.Stdout.WriteString(text)
}

func fireHook(
	played transcript,
	hooks map[string]string,
	event string,
	session string,
	prompt string,
) {
	command, ok := hooks[event]
	if !ok {
		return
	}
	payload := played.Payloads[event]
	if payload == "" {
		payload = defaultPayload(event)
	}
	payload = strings.NewReplacer("{session}", session, "{prompt}", prompt).Replace(payload)
	run := exec.CommandContext(context.Background(), "sh", "-c", command)
	run.Stdin = strings.NewReader(payload)
	_ = run.Run()
}

func fakeServe(played transcript) int {
	if played.Serve == "exit" {
		return 1
	}
	serve := peer.NewLinePeer(os.Stdin, os.Stdout)
	for {
		raw, err := serve.Read()
		if err != nil {
			return 0
		}
		var request struct {
			ID json.RawMessage `json:"id"`
		}
		unanswerable := json.Unmarshal(raw, &request) != nil || request.ID == nil
		if unanswerable || played.Serve == "hang" {
			continue
		}
		reply := map[string]any{"jsonrpc": "2.0", "id": request.ID, "result": map[string]any{}}
		if serve.WriteJSON(reply) != nil {
			return 0
		}
	}
}

func hookCommands(args []string) (commands map[string]string) {
	commands = map[string]string{}
	for index := 0; index+1 < len(args); index++ {
		if args[index] != "--hook" {
			continue
		}
		if name, command, ok := strings.Cut(args[index+1], "="); ok {
			commands[name] = command
		}
	}
	return commands
}

func sessionFile(id string) string {
	return filepath.Join(os.Getenv(homeEnv), "sessions", id+".jsonl")
}

func argAfter(
	args []string,
	flag string,
) string {
	for index := 0; index+1 < len(args); index++ {
		if args[index] == flag {
			return args[index+1]
		}
	}
	return ""
}

func waitForKill() {
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGTERM, syscall.SIGHUP)
	<-signals
	os.Exit(0)
}

type fakeFactory struct{}

func (fakeFactory) Runtime(
	_ context.Context,
	descriptor *spec.Descriptor,
) (
	conform.Runtime,
	error,
) {
	fake := &fakeRuntime{descriptor: descriptor}
	return conform.Runtime{
		Spawner: fake, Screens: fake, Hooks: fake, Resumes: fake, Argv: fake, Serving: fake, Versions: fake,
	}, nil
}

type fakeRuntime struct {
	descriptor *spec.Descriptor
}

func (f *fakeRuntime) SpawnPlan(
	templates template.Values,
	baseEnv []string,
	extra []spec.InjectStep,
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
		argv = append(argv, "--hook", event+"="+post)
	}
	for _, step := range extra {
		argv = append(argv, spec.ArgString(step.Args["positional"]))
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

type scenario struct {
	descriptor string
	transcript string
	turn       bool
	turnWindow time.Duration
	edit       func(string) string
}

func conformScenario(
	t *testing.T,
	run scenario,
) conform.LiveReport {
	t.Helper()
	t.Parallel()
	bin, err := os.Executable()
	require.NoError(t, err)
	raw, err := os.ReadFile(filepath.Join("testdata", "fakecli", run.descriptor))
	require.NoError(t, err)
	doc := strings.ReplaceAll(string(raw), "BIN", bin)
	if run.edit != nil {
		doc = run.edit(doc)
	}
	script, err := filepath.Abs(filepath.Join("testdata", "fakecli", "transcripts", run.transcript+".yaml"))
	require.NoError(t, err)
	turnWindow := cmp.Or(run.turnWindow, 10*time.Second)
	return conform.Conform(t.Context(), fakeFactory{}, []byte(doc), conform.LiveOptions{
		Turn:         run.turn,
		Prompt:       "hello fake",
		BootWindow:   3 * time.Second,
		ResumeWindow: 3 * time.Second,
		TurnTimeout:  turnWindow,
		ServeWindow:  3 * time.Second,
		Env:          append(os.Environ(), scriptEnv+"="+script, homeEnv+"="+t.TempDir()),
	}, svgicon.NewValidator())
}

func statuses(report conform.LiveReport) (byName map[string]conform.Status) {
	byName = map[string]conform.Status{}
	for _, step := range report.Steps {
		byName[step.Name] = step.Status
	}
	return byName
}

func stepNamed(
	t *testing.T,
	report conform.LiveReport,
	name string,
) conform.Step {
	t.Helper()
	index := slices.IndexFunc(report.Steps, func(step conform.Step) bool { return step.Name == name })
	require.GreaterOrEqual(t, index, 0, "no %s step in %+v", name, report.Steps)
	return report.Steps[index]
}

func TestConform_AHealthyCLIPassesEveryStep(t *testing.T) {
	report := conformScenario(t, scenario{descriptor: "descriptor.yaml", transcript: "healthy", turn: true})

	assert.Equal(t, map[string]conform.Status{
		"binary": "pass", "version": "pass", "flags": "pass", "tui_boot": "pass",
		"hooks": "pass", "turn": "pass", "resume_unknown": "pass",
		"api_serve": "skip",
	}, statuses(report), "%+v", report.Steps)
	assert.True(t, report.OK())
	assert.Contains(t, stepNamed(t, report, "hooks").Detail, "session_start, user_prompt, turn_stop")
	assert.Contains(t, stepNamed(t, report, "version").Detail, "1.4.2")
}

func TestConform_AStaticErrorRunsNothingLive(t *testing.T) {
	report := conformScenario(t, scenario{descriptor: "descriptor.yaml", transcript: "healthy", edit: func(doc string) string {
		return strings.Replace(doc, "hooks_injection:", "hooks_injecton:", 1)
	}})

	require.Len(t, report.Steps, 1)
	assert.Equal(t, "static", report.Steps[0].Name)
	assert.False(t, report.OK())
}
