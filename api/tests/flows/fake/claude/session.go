package main

import (
	"context"
	"strings"

	"github.com/google/uuid"
)

const (
	defaultPermissionMode = "default"
	defaultEffort         = "medium"
	defaultModel          = "fake-claude"
	sourceStartup         = "startup"
	sourceResume          = "resume"
	endReason             = "other"
	compactCommand        = "/compact"
)

type Session struct {
	config      SessionConfig
	wire        Wire
	background  *Background
	pending     []string
	started     bool
	exitDelayMS int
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
	s.wire.PromptID = uuid.NewString()
	s.config.Screen.Line("> " + prompt)
	current := &turn{session: s, id: uuid.NewString(), prompt: prompt}
	if strings.TrimSpace(prompt) == compactCommand {
		return current.compactManually(ctx)
	}
	s.config.Emitter.Emit(ctx, eventUserPromptSubmit, "", s.wire.UserPrompt(prompt))
	if err := current.play(ctx, s.config.Script.Steps, Scope{}); err != nil {
		return err
	}
	if !current.ended {
		current.stop(ctx, current.lastText)
	}
	return nil
}

func (s *Session) queue(
	prompt string,
) {
	s.pending = append(s.pending, prompt)
}
