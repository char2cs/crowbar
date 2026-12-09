package migration

import (
	"encoding/json"
	"fmt"
	"path"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

const (
	corpusAttachmentName = "note.txt"
	corpusRelayName      = "handoff.md"
	corpusPromptName     = "system.md"
)

func (b *corpusBuilder) addTranscript(
	chat domain.Chat,
	spec corpusChatSpec,
) {
	session := b.id("session")
	relay := ""
	if spec.Relay {
		relay = b.id("relay")
		b.addRelayFiles(chat.ID)
	}
	bound := fmt.Sprintf(`{"provider":%q,"sessionId":%q,"cause":"fresh","relayId":%q}`, chat.ProviderID, session, relay)
	b.row(chat.ID, ledger.KindSessionBound, "", bound)
	turn := b.id("turn")
	request := b.id("request")
	text := "please look at the workspace"
	if spec.Attachment {
		text = "see " + b.addAttachment(chat.ID)
	}
	b.row(chat.ID, ledger.KindUserMessage, turn,
		fmt.Sprintf(`{"requestId":%q,"text":%q,"origin":%q,"delivery":%q}`, request, text, ledger.OriginCrowbar, ledger.DeliveryAPI))
	b.row(chat.ID, ledger.KindTurnStarted, turn,
		fmt.Sprintf(`{"requestId":%q,"runnerId":%q,"provider":%q,"sessionId":%q}`, request, b.id("runner"), chat.ProviderID, session))
	b.row(chat.ID, ledger.KindAssistantText, turn,
		fmt.Sprintf(`{"messageId":%q,"index":%d,"final":true,"text":"done"}`, b.id("message"), ledger.IndexComplete))
	b.row(chat.ID, ledger.KindTurnEnded, turn, `{"status":"done"}`)
}

func (b *corpusBuilder) addAttachment(chatID string) string {
	ref := path.Join("chats", chatID, "attachments", corpusAttachmentName)
	b.file(ref, "attachment of "+chatID)
	return ref
}

func (b *corpusBuilder) addRelayFiles(chatID string) {
	b.file(path.Join("chats", chatID, "relay", corpusRelayName), "relay of "+chatID)
	b.file(path.Join("chats", chatID, "prompt-requests", corpusPromptName), "prompt of "+chatID)
}

func (b *corpusBuilder) row(
	chatID string,
	kind ledger.Kind,
	turnID string,
	body string,
) {
	rows := b.world.ledger[chatID]
	b.world.ledger[chatID] = append(rows, ledger.Row{
		ChatID: chatID,
		Seq:    int64(len(rows) + 1),
		Kind:   kind,
		TurnID: turnID,
		At:     b.clock(),
		Body:   json.RawMessage(body),
	})
}
