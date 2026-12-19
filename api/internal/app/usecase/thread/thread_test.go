package thread_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/prompt"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

const validID = "0b8f4f4e-62a1-4d57-9a53-3a0b1f2c4d5e"

func enginePorts(
	threads *agent.Threads,
	runs *agent.Runs,
	files *agent.Attachments,
	feed *agent.Feed,
) thread.Ports {
	return thread.Ports{
		Registry:      threads,
		Settings:      threads,
		SurfaceSetter: threads,
		MoveCanceller: threads,
		Prompter:      runs,
		Answerer:      runs,
		Stopper:       runs,
		Resumer:       runs,
		Storage:       files,
		Chunker:       files,
		Snapshots:     feed,
		Pages:         feed,
		Evidence:      feed,
		Surface:       feed,
	}
}

func TestEngineRolesFillThePorts(t *testing.T) {
	t.Parallel()

	usecase := thread.New(enginePorts(nil, nil, nil, nil))

	assert.NotNil(t, usecase.Reads)
}

type fakeAgent struct {
	err                error
	calls              []string
	thread             agent.Thread
	threads            []agent.Thread
	taken              []string
	snapshot           agent.ThreadSnapshot
	runner             string
	data               []byte
	handoff            string
	telemetry          agent.Telemetry
	noTelemetrySurface bool
	found              bool
	frames             []agent.Frame
	page               agent.RowsPage
	retryOf            string
	selection          *agent.ChatSelection
	retracted          agent.RetractResult
	terminal           string
}

func (f *fakeAgent) record(
	format string,
	args ...any,
) error {
	f.calls = append(f.calls, fmt.Sprintf(format, args...))
	return f.err
}

func (f *fakeAgent) Create(
	_ context.Context,
	req newthread.CreateRequest,
) (
	agent.Thread,
	error,
) {
	return f.thread, f.record("create %s %s", req.ID, req.Space)
}

func (f *fakeAgent) Submit(
	_ context.Context,
	req newthread.CreateRequest,
) error {
	return f.record("submit %s %s", req.ID, req.Space)
}

func (f *fakeAgent) Retry(
	_ context.Context,
	thread domainthread.ID,
) error {
	return f.record("retry %s", thread)
}

func (f *fakeAgent) MoveThread(
	_ context.Context,
	req structure.MoveThreadRequest,
) error {
	return f.record("move %s %s %d", req.ID, req.Parent, req.Index)
}

func (f *fakeAgent) Thread(
	_ context.Context,
	id string,
) (
	[]string,
	error,
) {
	return f.taken, f.record("delete %s", id)
}

func (f *fakeAgent) Get(
	_ context.Context,
	id string,
) (
	agent.Thread,
	error,
) {
	return f.thread, f.record("get %s", id)
}

func (f *fakeAgent) List(
	_ context.Context,
	spaceID string,
) (
	[]agent.Thread,
	error,
) {
	return f.threads, f.record("list %s", spaceID)
}

func (f *fakeAgent) Rename(
	_ context.Context,
	id string,
	title string,
	source string,
) error {
	return f.record("rename %s %s %s", id, title, source)
}

func (f *fakeAgent) SetPermissionLevel(
	_ context.Context,
	id string,
	level string,
) error {
	return f.record("level %s %s", id, level)
}

func (f *fakeAgent) SetSelection(
	_ context.Context,
	id string,
	model string,
	effort string,
) error {
	return f.record("selection %s %s %s", id, model, effort)
}

func (f *fakeAgent) SetSurface(
	_ context.Context,
	id string,
	surface string,
) (
	string,
	error,
) {
	return f.terminal, f.record("surface %s %s", id, surface)
}

func (f *fakeAgent) CancelMove(
	_ context.Context,
	id string,
	reason string,
) error {
	return f.record("cancel-move %s %s", id, reason)
}

func (f *fakeAgent) Send(
	ctx context.Context,
	threadID string,
	text string,
	requestID string,
	provider string,
	selection *agent.ChatSelection,
) (
	agent.PromptSubmission,
	error,
) {
	f.retryOf = prompt.RetryOf(ctx)
	f.selection = selection
	return agent.PromptSubmission{RunnerID: f.runner, TerminalSessionID: f.terminal}, f.record("send %s %s %s %s", threadID, text, requestID, provider)
}

func (f *fakeAgent) Retract(
	_ context.Context,
	threadID string,
	requestID string,
) (
	agent.RetractResult,
	error,
) {
	return f.retracted, f.record("retract %s %s", threadID, requestID)
}

func (f *fakeAgent) Answer(
	_ context.Context,
	threadID string,
	choiceID string,
	optionIDs []string,
	reason string,
	content []byte,
) error {
	return f.record("answer %s %s %v %s %d", threadID, choiceID, optionIDs, reason, len(content))
}

func (f *fakeAgent) AnswerTerminalWait(
	_ context.Context,
	threadID string,
	answerID string,
) error {
	return f.record("terminal-wait %s %s", threadID, answerID)
}

func (f *fakeAgent) Stop(
	_ context.Context,
	threadID string,
) error {
	return f.record("stop %s", threadID)
}

func (f *fakeAgent) Kill(
	_ context.Context,
	threadID string,
) error {
	return f.record("kill %s", threadID)
}

func (f *fakeAgent) StopShell(
	_ context.Context,
	threadID string,
	shellID string,
) error {
	return f.record("stop-shell %s %s", threadID, shellID)
}

func (f *fakeAgent) Resume(
	_ context.Context,
	threadID string,
) (
	string,
	error,
) {
	return f.runner, f.record("resume %s", threadID)
}

func (f *fakeAgent) Switch(
	_ context.Context,
	threadID string,
	providerID string,
	surface string,
) (
	string,
	error,
) {
	return f.runner, f.record("switch %s %s %s", threadID, providerID, surface)
}

func (f *fakeAgent) Compact(
	_ context.Context,
	threadID string,
) error {
	return f.record("compact %s", threadID)
}

func (f *fakeAgent) Snapshot(
	_ context.Context,
	threadID string,
) (
	agent.ThreadSnapshot,
	error,
) {
	return f.snapshot, f.record("snapshot %s", threadID)
}

func (f *fakeAgent) Subscribe(
	_ context.Context,
	threadID string,
	since int64,
	windowBytes int64,
) (
	frames <-chan agent.Frame,
	err error,
) {
	closed := make(chan agent.Frame, len(f.frames))
	for _, frame := range f.frames {
		closed <- frame
	}
	close(closed)
	return closed, f.record("subscribe %s %d %d", threadID, since, windowBytes)
}

func (f *fakeAgent) Rows(
	_ context.Context,
	threadID string,
	before int64,
	bytes int64,
) (
	agent.RowsPage,
	error,
) {
	return f.page, f.record("rows %s %d %d", threadID, before, bytes)
}

func (f *fakeAgent) Row(
	_ context.Context,
	threadID string,
	seq int64,
) (
	ledger.Row,
	error,
) {
	return ledger.Row{}, f.record("row %s %d", threadID, seq)
}

func (f *fakeAgent) TelemetryOnSurface(
	_ context.Context,
	_ string,
) bool {
	return !f.noTelemetrySurface
}

func (f *fakeAgent) Telemetry(
	threadID string,
) (
	agent.Telemetry,
	bool,
) {
	_ = f.record("telemetry %s", threadID)
	return f.telemetry, f.found
}

func (f *fakeAgent) Handoff(
	_ context.Context,
	threadID string,
) (
	string,
	error,
) {
	return f.handoff, f.record("handoff %s", threadID)
}

func (f *fakeAgent) Blob(
	_ context.Context,
	threadID string,
	ref string,
) (
	[]byte,
	error,
) {
	return f.data, f.record("blob %s %s", threadID, ref)
}

type fakeFiles struct {
	err    error
	calls  []string
	data   []byte
	stored agent.StoredAttachment
}

func (f *fakeFiles) record(
	format string,
	args ...any,
) error {
	f.calls = append(f.calls, fmt.Sprintf(format, args...))
	return f.err
}

func (f *fakeFiles) Upload(
	threadID string,
	uploadID string,
	originalName string,
	data []byte,
) (
	agent.StoredAttachment,
	error,
) {
	return f.stored, f.record("upload %s %s %s %d", threadID, uploadID, originalName, len(data))
}

func (f *fakeFiles) Get(
	threadID string,
	fileName string,
) (
	[]byte,
	string,
	error,
) {
	return f.data, "text/plain", f.record("read %s %s", threadID, fileName)
}

func (f *fakeFiles) Abort(
	threadID string,
	uploadID string,
) error {
	return f.record("abort %s %s", threadID, uploadID)
}

func (f *fakeFiles) Begin(
	threadID string,
	uploadID string,
	originalName string,
	size int64,
) (
	int64,
	error,
) {
	return size, f.record("begin %s %s %s %d", threadID, uploadID, originalName, size)
}

func (f *fakeFiles) Append(
	threadID string,
	uploadID string,
	offset int64,
	chunk io.Reader,
) (
	int64,
	error,
) {
	body, _ := io.ReadAll(chunk)
	return offset + int64(len(body)), f.record("append %s %s %d", threadID, uploadID, offset)
}

func (f *fakeFiles) Complete(
	threadID string,
	uploadID string,
	originalName string,
	size int64,
) (
	agent.StoredAttachment,
	error,
) {
	return f.stored, f.record("complete %s %s %s %d", threadID, uploadID, originalName, size)
}

func newUsecase(
	fake *fakeAgent,
	files *fakeFiles,
) thread.Usecase {
	return thread.New(thread.Ports{
		Creator:       fake,
		Submitter:     fake,
		Retrier:       fake,
		Mover:         fake,
		Deleter:       fake,
		Registry:      fake,
		Settings:      fake,
		SurfaceSetter: fake,
		MoveCanceller: fake,
		Prompter:      fake,
		Answerer:      fake,
		Stopper:       fake,
		Resumer:       fake,
		Storage:       files,
		Chunker:       files,
		Snapshots:     fake,
		Pages:         fake,
		Evidence:      fake,
		Surface:       fake,
	})
}

func TestNewWiresEveryRole(t *testing.T) {
	t.Parallel()

	usecase := newUsecase(&fakeAgent{}, &fakeFiles{})

	assert.NotNil(t, usecase.Creation)
	assert.NotNil(t, usecase.Retries)
	assert.NotNil(t, usecase.Reads)
	assert.NotNil(t, usecase.Edits)
	assert.NotNil(t, usecase.Surface)
	assert.NotNil(t, usecase.Structure)
	assert.NotNil(t, usecase.Prompts)
	assert.NotNil(t, usecase.Answers)
	assert.NotNil(t, usecase.Halts)
	assert.NotNil(t, usecase.Sessions)
	assert.NotNil(t, usecase.Attachments)
	assert.NotNil(t, usecase.Uploads)
	assert.NotNil(t, usecase.Feeds)
	assert.NotNil(t, usecase.Artifacts)
}

var errEngine = errors.New("engine failed")

type errCase struct {
	name  string
	run   func(usecase thread.Usecase) error
	fail  error
	calls []string
}

func runErrCases(
	t *testing.T,
	cases []errCase,
) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			checkCase(t, tc)
		})
	}
}

func checkCase(
	t *testing.T,
	tc errCase,
) {
	t.Helper()
	fake, files := &fakeAgent{}, &fakeFiles{}
	err := tc.run(newUsecase(fake, files))
	calls := append(fake.calls, files.calls...)
	if tc.fail != nil {
		require.ErrorIs(t, err, tc.fail)
		assert.Empty(t, calls)
		return
	}
	require.NoError(t, err)
	assert.Equal(t, tc.calls, calls)

	failing, failingFiles := &fakeAgent{err: errEngine}, &fakeFiles{err: errEngine}
	require.ErrorIs(t, tc.run(newUsecase(failing, failingFiles)), errEngine)
}
