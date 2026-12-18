package lifecycle_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type fakeScreens struct {
	bracketed bool
	err       error
}

func (s fakeScreens) BracketedPaste(
	_ string,
) (
	bool,
	error,
) {
	return s.bracketed, s.err
}

type fakeTypingTerminal struct {
	mu      sync.Mutex
	written []string
}

func (f *fakeTypingTerminal) CreateCommand(
	_ context.Context,
	_ string,
	_ string,
	_ []string,
	_ []string,
	_ func(int, string),
) (
	string,
	error,
) {
	return "", nil
}

func (f *fakeTypingTerminal) TerminateGraceful(
	_ context.Context,
	_ string,
) error {
	return nil
}

func (f *fakeTypingTerminal) Write(
	_ context.Context,
	sessionID string,
	data []byte,
) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.written = append(f.written, sessionID+":"+string(data))
	return nil
}

func typingDescriptor(
	interrupt string,
) *spawn.AliasDescriptor {
	return &spawn.AliasDescriptor{Presentation: descriptor.PresentationSpec{
		PromptSubmit: &descriptor.PromptSubmitSpec{Type: &descriptor.PromptTypeSpec{Interrupt: interrupt}},
	}}
}

type typedInterruptCase struct {
	name     string
	resolver fakeCapabilityDescriptors
	screens  fakeScreens
	wantFunc bool
}

func (c typedInterruptCase) run(
	t *testing.T,
) {
	t.Helper()
	terminal := &fakeTypingTerminal{}
	interrupter := lifecycle.NewStopInterrupter(newConns(), c.resolver, &fakeCalls{}, terminal, c.screens)
	interrupt := interrupter.For(context.Background(), session.Runner{ID: "r1", ProviderID: "codex", TerminalSession: "term-1"})
	require.Equal(t, c.wantFunc, interrupt != nil)
	requireTyped(t, interrupt, terminal)
}

func requireTyped(
	t *testing.T,
	interrupt func(context.Context),
	terminal *fakeTypingTerminal,
) {
	t.Helper()
	if interrupt == nil {
		return
	}
	interrupt(context.Background())
	require.Equal(t, []string{"term-1:\x03"}, terminal.written)
}

func TestStopInterrupterForTyped(t *testing.T) {
	bracketed := fakeScreens{bracketed: true}
	withKeys := fakeCapabilityDescriptors{d: typingDescriptor("\x03")}
	tests := []typedInterruptCase{
		{name: "types the interrupt into a bracketed-paste screen", resolver: withKeys, screens: bracketed, wantFunc: true},
		{name: "screen without bracketed paste", resolver: withKeys},
		{name: "screen unreadable", resolver: withKeys, screens: fakeScreens{err: errors.New("gone")}},
		{name: "descriptor declares no interrupt keys", resolver: fakeCapabilityDescriptors{d: typingDescriptor("")}, screens: bracketed},
		{name: "descriptor declares no typing", resolver: fakeCapabilityDescriptors{d: &spawn.AliasDescriptor{}}, screens: bracketed},
		{name: "descriptor unresolvable", resolver: fakeCapabilityDescriptors{err: errors.New("gone")}, screens: bracketed},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t)
		})
	}
}

func TestStopInterrupterForNoCarrier(t *testing.T) {
	interrupter := lifecycle.NewStopInterrupter(
		newConns(), fakeCapabilityDescriptors{d: typingDescriptor("\x03")}, &fakeCalls{}, &fakeTypingTerminal{}, fakeScreens{bracketed: true},
	)
	require.Nil(t, interrupter.For(context.Background(), session.Runner{ID: "r1"}))
}

func TestStopInterrupterForAPI(t *testing.T) {
	tests := []struct {
		name     string
		calls    *fakeCalls
		wantFunc bool
	}{
		{name: "declared interrupt event", calls: &fakeCalls{ok: true, wire: "api"}, wantFunc: true},
		{name: "interrupt is a prompt", calls: &fakeCalls{ok: true, wire: "prompt"}},
		{name: "no interrupt declared", calls: &fakeCalls{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			conns := newConns()
			conns.Set("r1", newConn(t))
			interrupter := lifecycle.NewStopInterrupter(
				conns, fakeCapabilityDescriptors{d: &spawn.AliasDescriptor{}}, tc.calls, &fakeTypingTerminal{}, fakeScreens{},
			)
			interrupt := interrupter.For(context.Background(), session.Runner{ID: "r1", ProviderID: "codex"})
			require.Equal(t, tc.wantFunc, interrupt != nil)
			require.Equal(t, []string{"interrupt"}, tc.calls.kinds)
		})
	}
}
