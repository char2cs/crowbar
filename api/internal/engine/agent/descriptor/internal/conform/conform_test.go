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
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/core/svgicon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/providerport"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/step"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/coerce"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/inject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/provider"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
	"github.com/char2cs/crowbar/api/internal/testutil/peer"
)

func TestConform_AHealthyCLIPassesEveryStep(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "healthy", Turn: true})

	assert.Equal(t, map[string]step.Status{
		"binary": "pass", "version": "pass", "flags": "pass", "tui_boot": "pass",
		"hooks": "pass", "turn": "pass", "resume_unknown": "pass",
		"api_serve": "skip",
	}, Statuses(report), "%+v", report.Steps)
	assert.True(t, report.OK())
	assert.Contains(t, StepNamed(t, report, "hooks").Detail, "session_start, user_prompt, turn_stop")
	assert.Contains(t, StepNamed(t, report, "version").Detail, "1.4.2")
}

func TestConform_AStaticErrorRunsNothingLive(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "healthy", Edit: func(doc string) string {
		return strings.Replace(doc, "hooks_injection:", "hooks_injecton:", 1)
	}})

	require.Len(t, report.Steps, 1)
	assert.Equal(t, "static", report.Steps[0].Name)
	assert.False(t, report.OK())
}

func TestMain(m *testing.M) {
	fakeMain(m)
}

const (
	bootWindow        = 3 * time.Second
	resumeWindow      = 3 * time.Second
	serveWindow       = 3 * time.Second
	defaultTurnWindow = 10 * time.Second
	fakePrompt        = "hello fake"
)

type Scenario struct {
	Descriptor string
	Transcript string
	Turn       bool
	TurnWindow time.Duration
	Edit       func(string) string
}

func Run(
	t *testing.T,
	run Scenario,
) live.Result {
	t.Helper()
	t.Parallel()
	bin, err := os.Executable()
	require.NoError(t, err)
	raw, err := os.ReadFile(filepath.Join(fixtureDir(), run.Descriptor))
	require.NoError(t, err)
	doc := strings.ReplaceAll(string(raw), "BIN", bin)
	if run.Edit != nil {
		doc = run.Edit(doc)
	}
	script, err := filepath.Abs(filepath.Join(fixtureDir(), "transcripts", run.Transcript+".yaml"))
	require.NoError(t, err)
	turnWindow := cmp.Or(run.TurnWindow, defaultTurnWindow)
	return conform.Conform(t.Context(), Factory{}, []byte(doc), live.Options{
		Turn:         run.Turn,
		Prompt:       fakePrompt,
		BootWindow:   bootWindow,
		ResumeWindow: resumeWindow,
		TurnTimeout:  turnWindow,
		ServeWindow:  serveWindow,
		Env:          append(os.Environ(), scriptEnv+"="+script, homeEnv+"="+t.TempDir()),
	}, svgicon.NewValidator())
}

func Statuses(report live.Result) (byName map[string]step.Status) {
	byName = map[string]step.Status{}
	for _, outcome := range report.Steps {
		byName[outcome.Name] = outcome.Status
	}
	return byName
}

func StepNamed(
	t *testing.T,
	report live.Result,
	name string,
) step.Outcome {
	t.Helper()
	index := slices.IndexFunc(report.Steps, func(outcome step.Outcome) bool { return outcome.Name == name })
	require.GreaterOrEqual(t, index, 0, "no %s step in %+v", name, report.Steps)
	return report.Steps[index]
}

func fixtureDir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "testdata", "fakecli")
}

const (
	scriptEnv   = "FAKECLI_SCRIPT"
	homeEnv     = "FAKECLI_HOME"
	fakeUserID  = "11111111-2222-4333-8444-555555555555"
	postFlag    = "--post"
	hookFlag    = "--hook"
	versionFlag = "--version"
	helpFlag    = "--help"
	serveVerb   = "app-server"
)

func fakeMain(m *testing.M) {
	if script := os.Getenv(scriptEnv); script != "" {
		os.Exit(runFake(script, os.Args[1:]))
	}
	os.Exit(m.Run())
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
	case slices.Contains(args, versionFlag):
		say(played.Version + "\n")
		return 0
	case slices.Contains(args, helpFlag):
		say(played.Help + "\n")
		return 0
	case len(args) > 0 && args[0] == serveVerb:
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

func say(text string) {
	_, _ = os.Stdout.WriteString(text)
}

func hookCommands(args []string) (commands map[string]string) {
	commands = map[string]string{}
	for index := 0; index+1 < len(args); index++ {
		if args[index] != hookFlag {
			continue
		}
		if name, command, ok := strings.Cut(args[index+1], "="); ok {
			commands[name] = command
		}
	}
	return commands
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
	for _, outcome := range extra {
		argv = append(argv, coerce.ArgString(outcome.Args["positional"]))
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

func sessionFile(id string) string {
	return filepath.Join(os.Getenv(homeEnv), "sessions", id+".jsonl")
}

func TestBinaryStep_AMissingBinaryStopsAtOnce(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "healthy", Edit: func(doc string) string {
		return strings.Replace(doc, "  cmd: /", "  cmd: /nonexistent/", 1)
	}})

	require.Len(t, report.Steps, 1)
	assert.Equal(t, step.StatusFail, report.Steps[0].Status)
	assert.Equal(t, "binary", report.Steps[0].Name)
	assert.Contains(t, report.Steps[0].Detail, "not installed or not on PATH")
}

func TestVersionStep_AVersionOutsideTheDeclaredRangeFails(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "healthy", Edit: func(doc string) string {
		return doc + "protocol_version: { min: \"2.0.0\" }\n"
	}})

	stepValue := StepNamed(t, report, "version")

	assert.Equal(t, step.StatusFail, stepValue.Status)
	assert.Contains(t, stepValue.Detail, "below 2.0.0")
}

func TestVersionStep_ACLIThatPrintsNoVersionNumberIsAWarning(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "no_version"})

	stepValue := StepNamed(t, report, "version")

	assert.Equal(t, step.StatusWarn, stepValue.Status)
	assert.Contains(t, stepValue.Detail, "no version number in: fakecli dev")
	assert.True(t, report.OK())
}

func TestFlagsStep_ADeclaredFlagTheHelpDoesNotMentionIsAWarning(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "quiet_boot"})

	stepValue := StepNamed(t, report, "flags")

	assert.Equal(t, step.StatusWarn, stepValue.Status)
	assert.Contains(t, stepValue.Detail, "--fake-tui")
	assert.NotContains(t, stepValue.Detail, "--resume")
	assert.True(t, report.OK())
}

func TestFlagsStep_EveryDeclaredFlagInTheHelpPasses(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "healthy"})

	stepValue := StepNamed(t, report, "flags")

	assert.Equal(t, step.StatusPass, stepValue.Status)
	assert.Equal(t, "every declared flag is documented", stepValue.Detail)
}

func TestCLIRun_ACLIThatFailsItsVersionAndHelpProbesIsReportedForBoth(t *testing.T) {
	bin, err := os.Executable()
	require.NoError(t, err)
	failing, err := exec.LookPath("false")
	require.NoError(t, err)

	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "healthy", Edit: func(doc string) string {
		return strings.Replace(doc, "cmd: "+bin, "cmd: "+failing, 1)
	}})

	version := StepNamed(t, report, "version")
	assert.Equal(t, step.StatusFail, version.Status)
	assert.Contains(t, version.Detail, "--version")
	assert.Contains(t, version.Detail, "exit status 1")
	flags := StepNamed(t, report, "flags")
	assert.Equal(t, step.StatusWarn, flags.Status)
	assert.Contains(t, flags.Detail, "--help failed")
	assert.False(t, report.OK())
}

func TestBootStep_ACLIThatDiesAtBootFails(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "crash_at_boot", Turn: true})

	boot := StepNamed(t, report, "tui_boot")

	assert.Equal(t, step.StatusFail, boot.Status)
	assert.Contains(t, boot.Detail, "exited 3")
	assert.Contains(t, boot.Detail, "config is corrupt", "the CLI's own last words are shown")
	assert.False(t, report.OK())
	assert.NotContains(t, Statuses(report), "hooks")
}

func TestBootStep_ATrustPromptParksTheRunWithoutAnsweringIt(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "trust_prompt", Turn: true})

	got := Statuses(report)

	assert.Equal(t, step.StatusWarn, got["tui_boot"])
	assert.Equal(t, step.StatusSkip, got["hooks"])
	assert.Equal(t, step.StatusSkip, got["turn"])
	assert.Equal(t, step.StatusWarn, got["resume_unknown"])
	assert.Contains(t, StepNamed(t, report, "tui_boot").Detail, "workspace_trust")
	assert.True(t, report.OK(), "a parked prompt is reported, not failed")
}

func TestBootStep_ABootWithNoBlockingPromptPasses(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "quiet_boot"})

	stepValue := StepNamed(t, report, "tui_boot")

	assert.Equal(t, step.StatusPass, stepValue.Status)
	assert.Contains(t, stepValue.Detail, "with no blocking prompt")
	assert.Positive(t, stepValue.Elapsed)
}

func TestHookStep_AHookPayloadTheDescriptorCannotReadFails(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "foreign_payload"})

	stepValue := StepNamed(t, report, "hooks")

	assert.Equal(t, step.StatusFail, stepValue.Status)
	assert.Contains(t, stepValue.Detail, "session_start")
}

func TestHookStep_WithoutATurnAQuietBootIsSkippedNotFailed(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "quiet_boot"})

	got := Statuses(report)

	assert.Equal(t, step.StatusSkip, got["hooks"])
	assert.Equal(t, step.StatusSkip, got["turn"])
	assert.True(t, report.OK())
}

func TestHookStep_WithATurnASilentCLIFails(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "quiet_boot", Turn: true, TurnWindow: shortTurn})

	stepValue := StepNamed(t, report, "hooks")

	assert.Equal(t, step.StatusFail, stepValue.Status)
	assert.Equal(t, "no hook ever reached the relay", stepValue.Detail)
}

func TestHookStep_EveryDeliveredHookIsNamedOnce(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "healthy", Turn: true})

	stepValue := StepNamed(t, report, "hooks")

	assert.Equal(t, step.StatusPass, stepValue.Status)
	assert.Equal(t, "delivered and parsed: session_start, user_prompt, turn_stop", stepValue.Detail)
}

const shortTurn = 500 * time.Millisecond

func TestTurnStep_ATurnIsSkippedUnlessRequested(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "healthy"})

	stepValue := StepNamed(t, report, "turn")

	assert.Equal(t, step.StatusSkip, stepValue.Status)
	assert.Contains(t, stepValue.Detail, "--turn")
}

func TestTurnStep_ATurnThatReportsTurnStopPasses(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "healthy", Turn: true})

	stepValue := StepNamed(t, report, "turn")

	assert.Equal(t, step.StatusPass, stepValue.Status)
	assert.Positive(t, stepValue.Elapsed)
}

func TestTurnStep_ATurnThatNeverReportsTurnStopFailsAtTheTimeout(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "turn_hooks_missing", Turn: true, TurnWindow: shortTurn})

	stepValue := StepNamed(t, report, "turn")

	assert.Equal(t, step.StatusFail, stepValue.Status)
	assert.Contains(t, stepValue.Detail, "no turn_stop within 500ms")
	assert.False(t, report.OK())
}

func TestResumeStep_AResumeOfAnUnknownSessionMustEnd(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "resume_hangs"})

	stepValue := StepNamed(t, report, "resume_unknown")

	assert.Equal(t, step.StatusFail, stepValue.Status)
	assert.Contains(t, stepValue.Detail, "still running")
}

func TestResumeStep_ARefusalTheDescriptorDoesNotRecogniseFails(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "resume_unrecognised"})

	stepValue := StepNamed(t, report, "resume_unknown")

	assert.Equal(t, step.StatusFail, stepValue.Status)
	assert.Contains(t, stepValue.Detail, "does not recognise")
}

func TestResumeStep_ARecognisedRefusalPasses(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "healthy"})

	stepValue := StepNamed(t, report, "resume_unknown")

	assert.Equal(t, step.StatusPass, stepValue.Status)
	assert.Contains(t, stepValue.Detail, "exited 1 refusing an unknown session: No conversation found with session ID")
}

func withoutLines(
	doc string,
	prefixes ...string,
) string {
	kept := []string{}
	for _, line := range strings.Split(doc, "\n") {
		if !startsWithAny(strings.TrimSpace(line), prefixes) {
			kept = append(kept, line)
		}
	}
	return strings.Join(kept, "\n")
}

func startsWithAny(
	text string,
	prefixes []string,
) bool {
	return slices.ContainsFunc(prefixes, func(prefix string) bool {
		return strings.HasPrefix(text, prefix)
	})
}

func TestResumeStep_ADescriptorWithoutARefusalOnlyWarns(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "healthy", Edit: func(doc string) string {
		return withoutLines(doc, "refused:")
	}})

	stepValue := StepNamed(t, report, "resume_unknown")

	assert.Equal(t, step.StatusWarn, stepValue.Status)
	assert.Contains(t, stepValue.Detail, "declare session.refused")
}

func TestResumeStep_ADescriptorWithoutAResumeIsSkipped(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "healthy", Edit: func(doc string) string {
		return withoutLines(doc, "resume:", "refused:", "persists:")
	}})

	stepValue := StepNamed(t, report, "resume_unknown")

	assert.Equal(t, step.StatusSkip, stepValue.Status)
	assert.Equal(t, "the descriptor declares no session.resume", stepValue.Detail)
}

func dialed(
	delivery string,
	extra string,
) func(string) string {
	return func(doc string) string {
		return asDialed(doc, delivery, extra)
	}
}

func asDialed(
	doc string,
	delivery string,
	extra string,
) string {
	formats := map[string]string{"websocket": "jsonrpc_text", "http": "sse"}
	doc = strings.Replace(doc, "delivery: stdio", "delivery: "+delivery, 1)
	doc = strings.Replace(doc, "format: ndjson", "format: "+formats[delivery], 1)
	return replaceServeLine(doc, extra)
}

func replaceServeLine(
	doc string,
	extra string,
) string {
	lines := strings.Split(doc, "\n")
	for index, line := range lines {
		if strings.HasPrefix(line, "    serve: ") {
			lines[index] = strings.TrimSuffix(extra, "\n")
		}
	}
	return strings.Join(lines, "\n")
}

func TestAPIServeStep_TheAppServerMustAnswerInitialize(t *testing.T) {
	cases := map[string]step.Status{
		"serve_answers": step.StatusPass,
		"serve_hangs":   step.StatusFail,
		"serve_exits":   step.StatusFail,
	}
	for transcript, want := range cases {
		t.Run(transcript, func(t *testing.T) {
			report := Run(t, Scenario{Descriptor: "serve.yaml", Transcript: transcript})

			outcome := StepNamed(t, report, "api_serve")

			assert.Equal(t, want, outcome.Status, outcome.Detail)
		})
	}
}

func TestAPIServeStep_ANonAPIProviderIsSkipped(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "healthy"})

	stepValue := StepNamed(t, report, "api_serve")

	assert.Equal(t, step.StatusSkip, stepValue.Status)
	assert.Equal(t, "not an api-transport provider", stepValue.Detail)
}

func TestAPIServeStep_ADialedProviderIsCheckedThroughItsConnectCommand(t *testing.T) {
	cases := map[string]struct {
		edit   func(string) string
		status step.Status
		detail string
	}{
		"websocket whose connect command fails": {
			dialed("websocket", "    connect: [/bin/sh, -c, 'exit 4']\n    connect_map: { url: url }\n"),
			step.StatusFail, "connect",
		},
		"websocket whose connect command succeeds": {
			dialed("websocket", "    connect: [/bin/sh, -c, 'exit 0']\n    connect_map: { url: url }\n"),
			step.StatusPass, "answered over the endpoint runtime.api.connect names",
		},
		"http opens nothing before its first request": {
			dialed("http", "    connect: [/bin/sh, -c, 'exit 0']\n    connect_map: { url: url }\n    requests:\n      create: { method: POST, path: /runs }\n    stream: { path: /events }\n"),
			step.StatusSkip, "http delivery opens no connection before its first request",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			report := Run(t, Scenario{Descriptor: "serve.yaml", Transcript: "serve_answers", Edit: tc.edit})

			outcome := StepNamed(t, report, "api_serve")

			assert.Equal(t, tc.status, outcome.Status, outcome.Detail)
			assert.Contains(t, outcome.Detail, tc.detail)
		})
	}
}
