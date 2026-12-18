package main

import (
	"context"
	"strings"
	"sync/atomic"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/utter"
)

const (
	defaultPermissionMode = "default"
	defaultEffort         = "medium"
	defaultModel          = "fake-claude"
	sourceStartup         = "startup"
	sourceResume          = "resume"
	endReason             = "other"
	compactCommand        = "/compact"
	interruptNotice       = "[interrupted]"
)

type Session struct {
	config      SessionConfig
	wire        Wire
	background  *Background
	pending     []string
	started     bool
	exitDelayMS int
	drafted     utter.Draft
	joining     bool
	quitReply   *string
}

func NewSession(
	config SessionConfig,
) *Session {
	return &Session{
		config:     config,
		background: &Background{},
		wire: Wire{
			SessionID:      config.ID,
			TranscriptPath: config.Home.TranscriptPath(config.Cwd, config.ID),
			Cwd:            config.Cwd,
			PermissionMode: defaultPermissionMode,
			Effort:         defaultEffort,
		},
	}
}

func (s *Session) Start(
	ctx context.Context,
) {
	s.announce(ctx, sourceStartup)
}

func (s *Session) Resume(
	ctx context.Context,
) {
	s.announce(ctx, sourceResume)
}

func (s *Session) announce(
	ctx context.Context,
	source string,
) {
	s.started = true
	s.config.Emitter.Emit(ctx, eventSessionStart, "", s.wire.SessionStart(source, defaultModel))
}

func (s *Session) Prompt(
	ctx context.Context,
	text string,
) error {
	s.pending = append(s.pending, text)
	for len(s.pending) > 0 {
		next := s.pending[0]
		s.pending = s.pending[1:]
		if err := s.runTurn(ctx, next); err != nil {
			return err
		}
	}
	return nil
}

func (s *Session) Close(
	ctx context.Context,
) {
	s.config.Sleeper(ctx, s.exitDelayMS)
	if s.quitReply != nil {
		s.config.Emitter.Emit(ctx, eventStop, "", s.wire.Stop(*s.quitReply, nil))
	}
	s.config.Emitter.Emit(ctx, eventSessionEnd, "", s.wire.SessionEnd(endReason))
	s.closeMCP()
}

func (s *Session) closeMCP() {
	if s.config.MCP == nil {
		return
	}
	if err := s.config.MCP.Close(); err != nil {
		s.config.Screen.Line(err.Error())
	}
}

func (s *Session) runTurn(
	ctx context.Context,
	prompt string,
) error {
	if !s.started {
		s.Start(ctx)
	}
	if err := s.config.Home.WriteSession(s.config.Cwd, s.config.ID); err != nil {
		return err
	}
	s.joining = false
	s.wire.PromptID = uuid.NewString()
	s.drafted = utter.Draft{}
	s.config.Screen.Line("> " + prompt)
	current := &turn{session: s, id: uuid.NewString(), prompt: prompt}
	if isCompactCommand(prompt) {
		return current.compactManually(ctx)
	}
	s.acknowledge(ctx, prompt)
	return s.perform(ctx, current)
}

func isCompactCommand(
	prompt string,
) bool {
	fields := strings.Fields(prompt)
	return len(fields) > 0 && fields[0] == compactCommand
}

func (s *Session) acknowledge(
	ctx context.Context,
	prompt string,
) {
	words, sent := prompt, true
	if receipt, found := s.config.Script.ReceiptFor(prompt); found {
		words, sent = receipt.Words(prompt)
	}
	if sent {
		s.config.Emitter.Emit(ctx, eventUserPromptSubmit, "", s.wire.UserPrompt(words))
	}
}

func (s *Session) perform(
	ctx context.Context,
	current *turn,
) error {
	s.config.Input.DiscardInterrupt()
	turnCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	var interrupted atomic.Bool
	go func() {
		select {
		case <-s.config.Input.Interrupts():
			interrupted.Store(true)
			cancel()
		case <-turnCtx.Done():
		}
	}()
	err := current.play(turnCtx, s.config.Script.Steps, Scope{})
	if interrupted.Load() {
		s.config.Screen.Line(interruptNotice)
		return nil
	}
	if err != nil {
		return err
	}
	if !current.ended {
		current.stop(ctx, current.lastText)
	}
	return nil
}

func (s *Session) Joining() bool {
	return s.joining
}

func (s *Session) queue(
	prompt string,
) {
	s.pending = append(s.pending, prompt)
}
