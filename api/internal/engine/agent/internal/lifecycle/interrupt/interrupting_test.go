package interrupt_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/interrupt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type fakeScreens struct {
	bracketed bool
	Err       error
}

func (s fakeScreens) BracketedPaste(
	_ string,
) (
	bool,
	error,
) {
	return s.bracketed, s.Err
}

type fakeTypingTerminal struct {
	mu      sync.Mutex
	written []string
}

func (f *fakeTypingTerminal) CreateCommand(
	_ context.Context,
	_ domainterminal.Owner,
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
	ctrlKey string,
) *spawn.AliasDescriptor {
	return &spawn.AliasDescriptor{Presentation: descriptor.PresentationSpec{
		PromptSubmit: &descriptor.PromptSubmitSpec{Type: &descriptor.PromptTypeSpec{Interrupt: ctrlKey}},
	}}
}

type typedInterruptCase struct {
	name     string
	resolver interrupt.FakeCapabilityDescriptors
	screens  fakeScreens
	wantFunc bool
}

func (c typedInterruptCase) run(
	t *testing.T,
) {
	t.Helper()
	terminal := &fakeTypingTerminal{}
	interrupter := interrupt.NewInterrupt(interrupt.NewConns(), c.resolver, (&interrupt.FakeCalls{}).OutboundCall, terminal, c.screens.BracketedPaste)
	stop := interrupter.For(context.Background(), model.Runner{ID: "r1", ProviderID: "codex", TerminalSession: "term-1"})
	require.Equal(t, c.wantFunc, stop != nil)
	requireTyped(t, stop, terminal)
}

func requireTyped(
	t *testing.T,
	stop func(context.Context),
	terminal *fakeTypingTerminal,
) {
	t.Helper()
	if stop == nil {
		return
	}
	stop(context.Background())
	require.Equal(t, []string{"term-1:\x03"}, terminal.written)
}

func TestStopInterrupterForTyped(t *testing.T) {
	bracketed := fakeScreens{bracketed: true}
	withKeys := interrupt.FakeCapabilityDescriptors{D: typingDescriptor("\x03")}
	tests := []typedInterruptCase{
		{name: "types the interrupt into a bracketed-paste screen", resolver: withKeys, screens: bracketed, wantFunc: true},
		{name: "screen without bracketed paste", resolver: withKeys},
		{name: "screen unreadable", resolver: withKeys, screens: fakeScreens{Err: errors.New("gone")}},
		{name: "descriptor declares no interrupt keys", resolver: interrupt.FakeCapabilityDescriptors{D: typingDescriptor("")}, screens: bracketed},
		{name: "descriptor declares no typing", resolver: interrupt.FakeCapabilityDescriptors{D: &spawn.AliasDescriptor{}}, screens: bracketed},
		{name: "descriptor unresolvable", resolver: interrupt.FakeCapabilityDescriptors{Err: errors.New("gone")}, screens: bracketed},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t)
		})
	}
}

func TestStopInterrupterForNoCarrier(t *testing.T) {
	interrupter := interrupt.NewInterrupt(
		interrupt.NewConns(), interrupt.FakeCapabilityDescriptors{D: typingDescriptor("\x03")}, (&interrupt.FakeCalls{}).OutboundCall, &fakeTypingTerminal{}, fakeScreens{bracketed: true}.BracketedPaste,
	)
	require.Nil(t, interrupter.For(context.Background(), model.Runner{ID: "r1"}))
}

func TestStopInterrupterForAPI(t *testing.T) {
	tests := []struct {
		name     string
		Calls    *interrupt.FakeCalls
		wantFunc bool
	}{
		{name: "declared interrupt event", Calls: &interrupt.FakeCalls{Ok: true, Wire: "api"}, wantFunc: true},
		{name: "interrupt is a prompt", Calls: &interrupt.FakeCalls{Ok: true, Wire: "prompt"}},
		{name: "no interrupt declared", Calls: &interrupt.FakeCalls{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			conns := interrupt.NewConns()
			conns.Set("r1", interrupt.NewConn(t))
			interrupter := interrupt.NewInterrupt(
				conns, interrupt.FakeCapabilityDescriptors{D: &spawn.AliasDescriptor{}}, tc.Calls.OutboundCall, &fakeTypingTerminal{}, fakeScreens{}.BracketedPaste,
			)
			stop := interrupter.For(context.Background(), model.Runner{ID: "r1", ProviderID: "codex"})
			require.Equal(t, tc.wantFunc, stop != nil)
			require.Equal(t, []string{"interrupt"}, tc.Calls.Kinds)
		})
	}
}
