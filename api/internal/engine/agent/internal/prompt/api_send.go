package prompt

import (
	"context"
	"errors"
	"fmt"
	"strings"

	modelsubmission "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
)

func (p *Prompt) sendOverAPI(
	ctx context.Context,
	sending request,
) (
	submission modelsubmission.Submission,
	handled bool,
	err error,
) {
	threadID := sending.record.ID
	if !p.deps.API.Connected(sending.live.ID) {
		return modelsubmission.Submission{}, false, nil
	}
	restart, err := p.selectionRestarts(ctx, threadID, sending.live, sending.target.Descriptor)
	if err != nil {
		return modelsubmission.Submission{}, true, fmt.Errorf("prompt: send: check selection restart: %w", err)
	}
	if restart {
		return modelsubmission.Submission{}, false, nil
	}
	dispatch, err := p.dispatchText(threadID, sending.text)
	if err != nil {
		return modelsubmission.Submission{}, true, fmt.Errorf("prompt: send: materialize attachments: %w", err)
	}
	note, err := p.record(ctx, Entry{
		ThreadID: threadID, RequestID: sending.id, Text: sending.text,
		Delivery: transcript.LedgerDeliveryAPI, Carrier: sending.live.ID,
	})
	if err != nil {
		return modelsubmission.Submission{}, true, err
	}
	session, err := p.boundSession(ctx, threadID, sending.live.ProviderID)
	if err != nil {
		return modelsubmission.Submission{}, true, p.fail(ctx, threadID, sending.id, err)
	}
	if note != "" {
		p.deps.Injections.RecordInjection(sending.live.ID, strings.TrimSpace(note))
	}
	if err := p.push(ctx, sending, session, note+dispatch); err != nil {
		return modelsubmission.Submission{}, true, p.fail(ctx, threadID, sending.id, p.pushFailure(ctx, sending, session, err))
	}
	submission, err = p.commitSpawn(ctx, threadID, sending.id, sending.live.ID)
	return submission, true, err
}

func (p *Prompt) push(
	ctx context.Context,
	sending request,
	sessionID string,
	text string,
) error {
	return p.deps.API.Push(ctx, sending.live.ID, map[string]string{
		"session_id": sessionID,
		"cwd":        sending.target.Cwd,
		"text":       text,
	})
}

func (p *Prompt) pushFailure(
	ctx context.Context,
	sending request,
	sessionID string,
	err error,
) error {
	if !errors.Is(err, protocol.ErrApidriverSessionLost) {
		return uncertainOutcome(ctx, "api push", err)
	}
	p.deps.Losses.LoseAPISession(ctx, sending.record.ID, sending.live, sessionID, err)
	return ErrSessionLost
}

func (p *Prompt) boundSession(
	ctx context.Context,
	threadID string,
	providerID string,
) (
	string,
	error,
) {
	st, err := p.deps.Ledger.State(ctx, threadID)
	if err != nil {
		return "", fmt.Errorf("prompt: bound session: %w", err)
	}
	conversation, ok := st.Conversation(providerID)
	if !ok || conversation.State != transcript.LedgerConversationBound {
		return "", nil
	}
	return conversation.SessionID, nil
}
