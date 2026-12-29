package session

import (
	"context"
	"strings"
	"sync/atomic"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/emission"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/host"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/payload"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/wire"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/tests/flows/fake/utter"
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
	config      emission.SessionConfig
	Wire        wire.Wire
	background  *payload.Background
	pending     []string
	started     bool
	exitDelayMS int
	Drafted     utter.Draft
	joining     bool
	quitReply   *string
	handover    handover
	pages       host.Pages
}

func NewSession(
	config emission.SessionConfig,
) *Session {
	return &Session{
		config:     config,
		background: &payload.Background{},
		Wire: wire.Wire{
			SessionID:      config.ID,
			TranscriptPath: config.Home.SessionPath(config.Cwd, config.ID),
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
	s.config.Emitter.Emit(ctx, wire.EventSessionStart, "", s.Wire.SessionStart(source, defaultModel))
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
		s.config.Emitter.Emit(ctx, wire.EventStop, "", s.Wire.Stop(*s.quitReply, nil))
	}
	s.config.Emitter.Emit(ctx, wire.EventSessionEnd, "", s.Wire.SessionEnd(endReason))
	s.closeMCP()
	s.closePages()
}

func (s *Session) closeMCP() {
	if s.config.MCP == nil {
		return
	}
	if err := s.config.MCP.Close(); err != nil {
		s.config.Screen.Line(err.Error())
	}
}

func (s *Session) closePages() {
	if err := s.pages.Close(); err != nil {
		s.config.Screen.Line(err.Error())
	}
}

func (s *Session) runTurn(
	ctx context.Context,
	prompt string,
) error {
	current, err := s.begin(ctx, prompt)
	if err != nil {
		return err
	}
	if isCompactCommand(prompt) {
		return current.compactManually(ctx)
	}
	s.acknowledge(ctx, prompt)
	return s.perform(ctx, current)
}

func (s *Session) runHanded(
	ctx context.Context,
	prompt string,
) error {
	current, err := s.begin(ctx, prompt)
	if err != nil {
		return err
	}
	return s.perform(ctx, current)
}

func (s *Session) begin(
	ctx context.Context,
	prompt string,
) (
	*turn,
	error,
) {
	if !s.started {
		s.Start(ctx)
	}
	if err := s.config.Home.WriteSession(s.config.Cwd, s.config.ID); err != nil {
		return nil, err
	}
	s.joining = false
	s.Wire.PromptID = uuid.NewString()
	s.Drafted = utter.Draft{}
	s.config.Screen.Line("> " + prompt)
	return &turn{session: s, id: uuid.NewString(), prompt: prompt}, nil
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
		s.config.Emitter.Emit(ctx, wire.EventUserPromptSubmit, "", s.Wire.UserPrompt(words))
	}
}

func (s *Session) perform(
	ctx context.Context,
	current *turn,
) error {
	s.config.Input.DiscardInterrupt()
	if s.config.Script.Composer.Announces(current.prompt) {
		s.handover.begin(s.Wire)
		defer s.handover.end()
		s.config.Line.Work()
		if err := s.config.Line.Settle(ctx); err != nil {
			return err
		}
	}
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
	err := current.play(turnCtx, s.config.Script.Steps, payload.Scope{})
	if interrupted.Load() {
		s.config.Screen.Line(interruptNotice)
		return nil
	}
	if err != nil {
		return err
	}
	if current.ended {
		return nil
	}
	return current.stop(ctx, current.lastText)
}

func (s *Session) Joining() bool {
	return s.joining
}

func (s *Session) queue(
	prompt string,
) {
	s.pending = append(s.pending, prompt)
}
