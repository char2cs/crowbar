package corpus

import (
	"fmt"
	"path"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/draft"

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
	b *draft.Builder,
	chat thread.ChatRecord,
	spec corpusChatSpec,
) {
	session := b.ID("session")
	relay := ""
	if spec.Relay {
		relay = b.ID("relay")
		addRelayFiles(b, chat.ID)
	}
	bound := fmt.Sprintf(`{"provider":%q,"sessionId":%q,"cause":"fresh","relayId":%q}`, chat.ProviderID, session, relay)
	b.Row(chat.ID, ledgerrow.KindSessionBound, "", bound)
	turn := b.ID("turn")
	request := b.ID("request")
	text := "please look at the workspace"
	if spec.Attachment {
		text = "see " + addAttachment(b, chat.ID)
	}
	b.Row(chat.ID, ledgerrow.KindUserMessage, turn,
		fmt.Sprintf(`{"requestId":%q,"text":%q,"origin":%q,"delivery":%q}`, request, text, prompt.OriginCrowbar, prompt.DeliveryAPI))
	b.Row(chat.ID, ledgerrow.KindTurnStarted, turn,
		fmt.Sprintf(`{"requestId":%q,"runnerId":%q,"provider":%q,"sessionId":%q}`, request, b.ID("runner"), chat.ProviderID, session))
	b.Row(chat.ID, ledgerrow.KindAssistantText, turn,
		fmt.Sprintf(`{"messageId":%q,"index":%d,"final":true,"text":"done"}`, b.ID("message"), message.IndexComplete))
	b.Row(chat.ID, ledgerrow.KindTurnEnded, turn, `{"status":"done"}`)
}

func addAttachment(
	b *draft.Builder,
	chatID string,
) string {
	ref := path.Join("chats", chatID, "attachments", corpusAttachmentName)
	b.File(ref, "attachment of "+chatID)
	return ref
}

func addRelayFiles(
	b *draft.Builder,
	chatID string,
) {
	b.File(path.Join("chats", chatID, "relay", corpusRelayName), "relay of "+chatID)
	b.File(path.Join("chats", chatID, "prompt-requests", corpusPromptName), "prompt of "+chatID)
}
