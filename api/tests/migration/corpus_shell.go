package migration

import (
	"fmt"
	"path/filepath"
)

const (
	corpusLayoutVersion = 4
	corpusReviewPane    = "core.review"
)

func (b *corpusBuilder) addShellFiles() {
	b.shellFile("settings.json", `{"compactGitStatusBadges":true,"showGitStatusInFileTree":false,"navigation.sidebarGit":"mod+4"}`)
	b.shellFile("layout.json", b.layoutJSON())
	b.shellFile("sidebar.json", `{"folded":[],"width":280,"side":"left","mode":"threads"}`)
	b.shellFile("chosen-spaces.json", "{}")
	b.shellFile("editor-drafts.json", "{}")
	b.shellFile("window.json", `{"width":1280,"height":800}`)
	b.shellFile("hosts.json", `[]`)
	b.shellFile("host-notes.json", "{}")
}

func (b *corpusBuilder) shellFile(
	name string,
	data string,
) {
	b.file(filepath.Join("shell", name), data)
}

func (b *corpusBuilder) layoutJSON() string {
	chat := ""
	if len(b.world.chats) > 0 {
		chat = b.world.chats[0].ID
	}
	pane := fmt.Sprintf(`{"paneId":"review","type":%q,"params":{"chatId":%q},"state":null}`, corpusReviewPane, chat)
	tree := `{"node":"leaf","chat":"review","tabs":["review"],"active":"review","pinned":0,"editorOpen":true,"chatSelected":false}`
	tab := fmt.Sprintf(`{"id":1,"title":"review","space":"","tree":%s,"focused":"review","panes":{"review":%s}}`, tree, pane)
	return fmt.Sprintf(`{"version":%d,"shown":{"":1},"tabs":[%s]}`, corpusLayoutVersion, tab)
}
