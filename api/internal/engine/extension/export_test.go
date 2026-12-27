package extension

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/continuation"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interopport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/courier"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/schedule"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/supplier"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/signal"
)

func engineOf(
	t *testing.T,
	ext Extension,
) *engine {
	t.Helper()
	impl, ok := ext.Process.(*engine)
	require.True(t, ok)
	return impl
}

func UseContainmentClock(
	t *testing.T,
	ext Extension,
	now func() time.Time,
	signals signal.Sender,
) {
	t.Helper()
	impl := engineOf(t, ext)
	impl.signals = signals
	impl.containment = containment.New(now, impl.crashObserver(context.Background()))
}

func CrashTeardownLocked(
	t *testing.T,
	ext Extension,
) bool {
	t.Helper()
	impl := engineOf(t, ext)
	if !impl.crashing.TryLock() {
		return true
	}
	impl.crashing.Unlock()
	return false
}

func TearDownCrashed(
	t *testing.T,
	ext Extension,
	id domainextension.ID,
) {
	t.Helper()
	engineOf(t, ext).tearDownCrashed(context.Background(), id)
}

type TimerLog struct {
	mu     sync.Mutex
	events []string
	During func()
}

func (l *TimerLog) Register(
	id domainextension.ID,
	_ []schedule.Entry,
) error {
	if l.During != nil {
		l.During()
	}
	l.record("register " + id.String())
	return nil
}

func (l *TimerLog) Unregister(
	id domainextension.ID,
) {
	l.record("unregister " + id.String())
}

func (l *TimerLog) Events() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.Clone(l.events)
}

func (l *TimerLog) record(
	entry string,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.events = append(l.events, entry)
}

func RecordTimers(
	t *testing.T,
	ext Extension,
) (
	log *TimerLog,
) {
	t.Helper()
	log = &TimerLog{}
	engineOf(t, ext).timers.Registrar = log
	return log
}

type SubjectLog struct {
	Calls []string
}

func (l *SubjectLog) Open(
	subject schedule.Subject,
) {
	l.Calls = append(l.Calls, fmt.Sprintf("open space=%s thread=%s", subject.SpaceID, subject.ThreadID))
}

func (l *SubjectLog) Close(
	subject schedule.Subject,
) {
	l.Calls = append(l.Calls, fmt.Sprintf("close space=%s thread=%s", subject.SpaceID, subject.ThreadID))
}

func RecordSubjects(
	t *testing.T,
	ext Extension,
) (
	log *SubjectLog,
) {
	t.Helper()
	log = &SubjectLog{}
	engineOf(t, ext).timers.Opened = log
	return log
}

func NewDispatcher(
	t *testing.T,
	ext Extension,
) schedule.DispatchFunc {
	t.Helper()
	return schedule.DispatchFunc(engineOf(t, ext).dispatch)
}

type ErrandLog struct {
	Sent []courier.Errand
}

func (l *ErrandLog) Send(
	errands ...courier.Errand,
) {
	l.Sent = append(l.Sent, errands...)
}

func RecordErrands(
	t *testing.T,
	ext Extension,
) (
	log *ErrandLog,
) {
	t.Helper()
	log = &ErrandLog{}
	engineOf(t, ext).errands.Sender = log
	return log
}

func NewCarrier(
	t *testing.T,
	ext Extension,
) courier.Carrier {
	t.Helper()
	return carrier{engine: engineOf(t, ext)}
}

func NewProviders(
	t *testing.T,
	ext Extension,
) interopport.InteropProviders {
	t.Helper()
	return supplier.Router(engineOf(t, ext).serve)
}

func StartOperation(
	ctx context.Context,
	t *testing.T,
	ext Extension,
	owner domainextension.ID,
) (
	string,
	error,
) {
	t.Helper()
	return engineOf(t, ext).operations.Start(ctx, owner, "space-1", "demo.job", "job", "", "", event.UserOrigin())
}

func StartLabelled(
	ctx context.Context,
	t *testing.T,
	ext Extension,
	owner domainextension.ID,
	label string,
) (
	string,
	error,
) {
	t.Helper()
	return engineOf(t, ext).operations.Start(ctx, owner, "space-1", "demo.job", label, "", "", event.UserOrigin())
}

func UseContinuationClock(
	t *testing.T,
	ext Extension,
	clock interface {
		Now() time.Time
		After(delay time.Duration) <-chan time.Time
	},
) {
	t.Helper()
	engineOf(t, ext).continuations = continuation.New(clock)
}
