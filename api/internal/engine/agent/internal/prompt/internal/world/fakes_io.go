package world

import (
	"context"
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/target"
)

type Agents struct {
	ByProvider map[string]*descriptor.Descriptor
	Err        error
}

func (a *Agents) Resolve(
	_ context.Context,
	_ string,
	providerID string,
) (
	target.Target,
	error,
) {
	if a.Err != nil {
		return target.Target{}, a.Err
	}
	return target.Target{Descriptor: a.ByProvider[providerID], Cwd: "/work"}, nil
}

type homes struct{ dir string }

func (h homes) Home() (
	string,
	error,
) {
	return h.dir, nil
}

type API struct {
	mu     sync.Mutex
	Links  map[string]bool
	Pushed []map[string]string
	Err    error
}

func (a *API) Push(
	_ context.Context,
	_ string,
	values map[string]string,
) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.Pushed = append(a.Pushed, values)
	return a.Err
}

func (a *API) Connected(
	runnerID string,
) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.Links[runnerID]
}

type Screens struct{ State terminal.ScreenState }

func (s *Screens) Screen(
	string,
) (
	terminal.ScreenState,
	error,
) {
	return s.State, nil
}

type Attached map[string]bool

func (a Attached) Attached(
	runnerID string,
) bool {
	return a[runnerID]
}

type sigils struct{}

func (sigils) Guard(
	_ []string,
	_ string,
	_ string,
	text string,
) string {
	return text
}

type Offers struct{ ModelList, EffortList []string }

func (o Offers) Models(
	*descriptor.Descriptor,
) []string {
	return o.ModelList
}

func (o Offers) Efforts(
	*descriptor.Descriptor,
	string,
) []string {
	return o.EffortList
}

type Handoffs struct {
	Conversation string
	Past         []domain.LedgerTurn
	Assembled    int
	Resuming     bool
	LeftAt       time.Time
}

func (h *Handoffs) AssembleFresh(
	context.Context,
	string,
) (
	string,
	error,
) {
	h.Assembled++
	h.Resuming = false
	return h.Conversation, nil
}

func (h *Handoffs) AssembleResumed(
	_ context.Context,
	_ string,
	LeftAt time.Time,
) (
	string,
	error,
) {
	h.Assembled++
	h.Resuming, h.LeftAt = true, LeftAt
	return h.Conversation, nil
}

func (h *Handoffs) Turns(
	context.Context,
	string,
) (
	[]domain.LedgerTurn,
	error,
) {
	return h.Past, nil
}

type Providers struct{ Err error }

func (p *Providers) RequireEnabled(
	context.Context,
	string,
) error {
	return p.Err
}

type snapshots struct{}

func (snapshots) Touch(
	context.Context,
	string,
) {
}

type sweep struct{ threads []string }

func (s sweep) OpenChats(
	context.Context,
) (
	[]string,
	error,
) {
	return s.threads, nil
}

func (s sweep) CompactingChats(
	context.Context,
) (
	[]string,
	error,
) {
	return nil, nil
}

func (s sweep) Forget(
	context.Context,
	string,
) error {
	return nil
}
