package relay

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	modelsession "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
)

type relaying struct {
	deps Deps
}

func NewSender(
	deps Deps,
) Sender {
	return &relaying{deps: deps}
}

func (s *relaying) Send(
	ctx context.Context,
	sending submission.Request[*mapping.AliasDescriptor],
) (
	sent submission.Submission,
	handled bool,
	err error,
) {
	threadID := sending.Record.ID
	if !s.deps.Connected(sending.Live.ID) {
		return submission.Submission{}, false, nil
	}
	restart, err := s.deps.Selection(ctx, threadID, sending.Live, sending.Target.Descriptor)
	if err != nil {
		return submission.Submission{}, true, fmt.Errorf("prompt: send: check selection restart: %w", err)
	}
	if restart {
		return submission.Submission{}, false, nil
	}
	dispatch, err := s.deps.Dispatch(threadID, sending.Text)
	if err != nil {
		return submission.Submission{}, true, fmt.Errorf("prompt: send: materialize attachments: %w", err)
	}
	note, err := s.deps.Record(ctx, ledger.Entry{
		ThreadID: threadID, RequestID: sending.ID, Text: sending.Text, Lead: sending.Lead,
		Delivery: prompt.DeliveryAPI, Carrier: sending.Live.ID,
	})
	if err != nil {
		return submission.Submission{}, true, err
	}
	session, err := s.boundSession(ctx, threadID, sending.Live.ProviderID)
	if err != nil {
		return submission.Submission{}, true, s.deps.Fail(ctx, threadID, sending.ID, err)
	}
	if note != "" {
		s.deps.RecordInjection(sending.Live.ID, strings.TrimSpace(note))
	}
	if err := s.push(ctx, sending, session, note+dispatch); err != nil {
		return submission.Submission{}, true, s.deps.Fail(ctx, threadID, sending.ID, s.pushFailure(ctx, sending, session, err))
	}
	sent, err = s.deps.Commit(ctx, threadID, sending.ID, sending.Live.ID)
	return sent, true, err
}

func (s *relaying) push(
	ctx context.Context,
	sending submission.Request[*mapping.AliasDescriptor],
	sessionID string,
	text string,
) error {
	return s.deps.Push(ctx, sending.Live.ID, map[string]string{
		"session_id": sessionID,
		"cwd":        sending.Target.Cwd,
		"text":       text,
	})
}

func (s *relaying) pushFailure(
	ctx context.Context,
	sending submission.Request[*mapping.AliasDescriptor],
	sessionID string,
	err error,
) error {
	if !errors.Is(err, protocol.ErrApidriverSessionLost) {
		return submission.Uncertain(ctx, "api push", err)
	}
	s.deps.LoseAPISession(ctx, sending.Record.ID, sending.Live, sessionID, err)
	return submission.ErrSessionLost
}

func (s *relaying) boundSession(
	ctx context.Context,
	threadID string,
	providerID string,
) (
	string,
	error,
) {
	st, err := s.deps.Ledger.State(ctx, threadID)
	if err != nil {
		return "", fmt.Errorf("prompt: bound session: %w", err)
	}
	conversation, ok := st.Conversation(providerID)
	if !ok || conversation.State != modelsession.ConversationBound {
		return "", nil
	}
	return conversation.SessionID, nil
}
