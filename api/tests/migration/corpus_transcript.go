package migration

import (
	"encoding/json"
	"fmt"
	"path"

	"github.com/char2cs/crowbar/api/tests/migration/legacy/thread"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

const (
	corpusAttachmentName = "note.txt"
	corpusRelayName      = "handoff.md"
	corpusPromptName     = "system.md"
)

func addTranscript(
	b *corpusBuilder,
	chat thread.ChatRecord,
	spec corpusChatSpec,
) {
	session := b.id("session")
	relay := ""
	if spec.Relay {
		relay = b.id("relay")
		addRelayFiles(b, chat.ID)
	}
	bound := fmt.Sprintf(`{"provider":%q,"sessionId":%q,"cause":"fresh","relayId":%q}`, chat.ProviderID, session, relay)
	b.row(chat.ID, ledgerrow.KindSessionBound, "", bound)
	turn := b.id("turn")
	request := b.id("request")
	text := "please look at the workspace"
	if spec.Attachment {
		text = "see " + addAttachment(b, chat.ID)
	}
	b.row(chat.ID, ledgerrow.KindUserMessage, turn,
		fmt.Sprintf(`{"requestId":%q,"text":%q,"origin":%q,"delivery":%q}`, request, text, prompt.OriginCrowbar, prompt.DeliveryAPI))
	b.row(chat.ID, ledgerrow.KindTurnStarted, turn,
		fmt.Sprintf(`{"requestId":%q,"runnerId":%q,"provider":%q,"sessionId":%q}`, request, b.id("runner"), chat.ProviderID, session))
	b.row(chat.ID, ledgerrow.KindAssistantText, turn,
		fmt.Sprintf(`{"messageId":%q,"index":%d,"final":true,"text":"done"}`, b.id("message"), message.IndexComplete))
	b.row(chat.ID, ledgerrow.KindTurnEnded, turn, `{"status":"done"}`)
}

func addAttachment(
	b *corpusBuilder,
	chatID string,
) string {
	ref := path.Join("chats", chatID, "attachments", corpusAttachmentName)
	b.file(ref, "attachment of "+chatID)
	return ref
}

func addRelayFiles(
	b *corpusBuilder,
	chatID string,
) {
	b.file(path.Join("chats", chatID, "relay", corpusRelayName), "relay of "+chatID)
	b.file(path.Join("chats", chatID, "prompt-requests", corpusPromptName), "prompt of "+chatID)
}

func (b *corpusBuilder) row(
	chatID string,
	kind ledgerrow.Kind,
	turnID string,
	body string,
) {
	rows := b.world.ledger[chatID]
	b.world.ledger[chatID] = append(rows, ledgerrow.Row{
		ChatID: chatID,
		Seq:    int64(len(rows) + 1),
		Kind:   kind,
		TurnID: turnID,
		At:     b.clock(),
		Body:   json.RawMessage(body),
	})
}
