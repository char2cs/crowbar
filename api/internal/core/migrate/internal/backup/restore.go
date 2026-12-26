package backup

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/durable"
)

const restoreNoteName = "README.txt"

const restoreNote = `Each file here is the Crowbar home as it stood before a migration rewrote it:
state/, LAYOUT and migrate/ledger.jsonl, and the files outside state/ the
migration read. Crowbar keeps the newest one and deletes the older ones once a
later migration completed.

To roll back to one: quit Crowbar, then

    cd <the Crowbar home>
    rm -rf state
    tar -xzf migrate/backups/<run-id>.tar.gz

The next start of a Crowbar that knows the migration runs it again; an older
Crowbar finds the home as it was before. An older Crowbar started on a home
that was not restored finds its own databases gone and shows chats without
their history.

A restore puts back only what is listed above: files a migration moved
elsewhere in the home without changing them (chat attachments) stay where it
moved them; move them back by hand if an older Crowbar needs them.
migrate/ledger.jsonl and the daemon log name what was moved.

Turns an older Crowbar adds after the migration are imported by the next start
of a newer one, except in a chat the newer one has written to since: those stay
in the older Crowbar's files, and the daemon log names the chat.

A directory instead of a .tar.gz is a backup from an earlier build: copy its
state/, LAYOUT and ledger.jsonl back to state/, LAYOUT and migrate/ledger.jsonl.
`

func NotePath(
	h home.Home,
) string {
	return filepath.Join(dirOf(h), restoreNoteName)
}

func WriteRestoreNote(
	h home.Home,
) error {
	path := NotePath(h)
	if err := os.WriteFile(path, []byte(restoreNote), durable.PrivateFileMode); err != nil {
		return fmt.Errorf("migrate: write %s: %w", path, err)
	}
	return nil
}

func RestoreHint(
	h home.Home,
	path string,
) string {
	return fmt.Sprintf("quit Crowbar; cd %s && rm -rf state && tar -xzf %s", h.Root(), homeRel(h, path))
}
