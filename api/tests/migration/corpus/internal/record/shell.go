package record

import (
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/draft"
)

const (
	corpusLayoutVersion = 4
	corpusReviewPane    = "core.review"
)

func AddShellFiles(
	b *draft.Builder,
) {
	shellFile(b, "settings.json", `{"compactGitStatusBadges":true,"showGitStatusInFileTree":false,"navigation.sidebarGit":"mod+4"}`)
	shellFile(b, "layout.json", layoutJSON(b))
	shellFile(b, "sidebar.json", `{"folded":[],"width":280,"side":"left","mode":"threads"}`)
	shellFile(b, "chosen-spaces.json", "{}")
	shellFile(b, "editor-drafts.json", "{}")
	shellFile(b, "window.json", `{"width":1280,"height":800}`)
	shellFile(b, "hosts.json", `[]`)
	shellFile(b, "host-notes.json", "{}")
}

func shellFile(
	b *draft.Builder,
	name string,
	data string,
) {
	b.File(filepath.Join("shell", name), data)
}

func layoutJSON(
	b *draft.Builder,
) string {
	chat := ""
	if len(b.World.Chats) > 0 {
		chat = b.World.Chats[0].ID
	}
	pane := fmt.Sprintf(`{"paneId":"review","type":%q,"params":{"chatId":%q},"state":null}`, corpusReviewPane, chat)
	tree := `{"node":"leaf","chat":"review","tabs":["review"],"active":"review","pinned":0,"editorOpen":true,"chatSelected":false}`
	tab := fmt.Sprintf(`{"id":1,"title":"review","space":"","tree":%s,"focused":"review","panes":{"review":%s}}`, tree, pane)
	return fmt.Sprintf(`{"version":%d,"shown":{"":1},"tabs":[%s]}`, corpusLayoutVersion, tab)
}
