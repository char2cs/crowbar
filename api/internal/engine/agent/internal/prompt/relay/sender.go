package relay

import (
	"context"
	"errors"
	"fmt"
	"strings"

	modelsubmission "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/entry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/refusal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/request"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/settle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type Sender struct {
	deps Deps
}

func NewSender(
	deps Deps,
) *Sender {
	return &Sender{deps: deps}
}

func (s *Sender) Send(
	ctx context.Context,
	sending request.Request,
) (
	submission modelsubmission.Submission,
	handled bool,
	err error,
) {
	threadID := sending.Record.ID
	if !s.deps.API.Connected(sending.Live.ID) {
		return modelsubmission.Submission{}, false, nil
	}
	restart, err := s.deps.Restarter.Selection(ctx, threadID, sending.Live, sending.Target.Descriptor)
	if err != nil {
		return modelsubmission.Submission{}, true, fmt.Errorf("prompt: send: check selection restart: %w", err)
	}
	if restart {
		return modelsubmission.Submission{}, false, nil
	}
	dispatch, err := s.deps.Dispatcher.Dispatch(threadID, sending.Text)
	if err != nil {
		return modelsubmission.Submission{}, true, fmt.Errorf("prompt: send: materialize attachments: %w", err)
	}
	note, err := s.deps.Recorder.Record(ctx, entry.Entry{
		ThreadID: threadID, RequestID: sending.ID, Text: sending.Text,
		Delivery: transcript.LedgerDeliveryAPI, Carrier: sending.Live.ID,
	})
	if err != nil {
		return modelsubmission.Submission{}, true, err
	}
	session, err := s.boundSession(ctx, threadID, sending.Live.ProviderID)
	if err != nil {
		return modelsubmission.Submission{}, true, s.deps.Settler.Fail(ctx, threadID, sending.ID, err)
	}
	if note != "" {
		s.deps.Injections.RecordInjection(sending.Live.ID, strings.TrimSpace(note))
	}
	if err := s.push(ctx, sending, session, note+dispatch); err != nil {
		return modelsubmission.Submission{}, true, s.deps.Settler.Fail(ctx, threadID, sending.ID, s.pushFailure(ctx, sending, session, err))
	}
	submission, err = s.deps.Carrier.Commit(ctx, threadID, sending.ID, sending.Live.ID)
	return submission, true, err
}

func (s *Sender) push(
	ctx context.Context,
	sending request.Request,
	sessionID string,
	text string,
) error {
	return s.deps.API.Push(ctx, sending.Live.ID, map[string]string{
		"session_id": sessionID,
		"cwd":        sending.Target.Cwd,
		"text":       text,
	})
}

func (s *Sender) pushFailure(
	ctx context.Context,
	sending request.Request,
	sessionID string,
	err error,
) error {
	if !errors.Is(err, protocol.ErrApidriverSessionLost) {
		return settle.Uncertain(ctx, "api push", err)
	}
	s.deps.Losses.LoseAPISession(ctx, sending.Record.ID, sending.Live, sessionID, err)
	return refusal.ErrSessionLost
}

func (s *Sender) boundSession(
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
	if !ok || conversation.State != transcript.LedgerConversationBound {
		return "", nil
	}
	return conversation.SessionID, nil
}
