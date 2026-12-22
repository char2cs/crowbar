package migration

import (
	"fmt"
	"path/filepath"
)

const (
	corpusLayoutVersion = 4
	corpusReviewPane    = "core.review"
)

func addShellFiles(
	b *corpusBuilder,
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
	b *corpusBuilder,
	name string,
	data string,
) {
	b.file(filepath.Join("shell", name), data)
}

func layoutJSON(
	b *corpusBuilder,
) string {
	chat := ""
	if len(b.world.chats) > 0 {
		chat = b.world.chats[0].ID
	}
	pane := fmt.Sprintf(`{"paneId":"review","type":%q,"params":{"chatId":%q},"state":null}`, corpusReviewPane, chat)
	tree := `{"node":"leaf","chat":"review","tabs":["review"],"active":"review","pinned":0,"editorOpen":true,"chatSelected":false}`
	tab := fmt.Sprintf(`{"id":1,"title":"review","space":"","tree":%s,"focused":"review","panes":{"review":%s}}`, tree, pane)
	return fmt.Sprintf(`{"version":%d,"shown":{"":1},"tabs":[%s]}`, corpusLayoutVersion, tab)
}
