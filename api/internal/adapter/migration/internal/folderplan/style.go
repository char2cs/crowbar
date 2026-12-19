package folderplan

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/narrow"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
	"github.com/char2cs/crowbar/api/internal/core/home"
	domainstyle "github.com/char2cs/crowbar/api/internal/domain/folder/style"
)

func repoStyle(
	r workspace.Repository,
) (
	style domainstyle.Style,
) {
	return domainstyle.Style{
		Icon:      r.AvatarEmoji,
		TitleFrom: domainstyle.TitleFromLabel,
		Font:      domainstyle.FontMono,
		Label:     cmp.Or(r.Name, r.AvatarLabel, r.ID),
	}
}

func worktreeStyle(
	w workspace.Workspace,
) (
	style domainstyle.Style,
) {
	style = domainstyle.Style{TitleFrom: domainstyle.TitleFromThread, Label: cmp.Or(w.RefName, w.ID)}
	if w.Status == workspace.StatusLocked {
		style.TitleFrom = domainstyle.TitleFromLabel
		style.Font = domainstyle.FontMono
	}
	return style
}

const legacyIconFile = "icon"

func repoImage(
	h home.Home,
	r workspace.Repository,
) (
	image []byte,
	err error,
) {
	if r.AvatarEmoji != "" || !r.AvatarHasIcon {
		return nil, nil
	}
	path := filepath.Join(h.Root(), narrow.ProjectsDir, r.ProjectID, r.ID, legacyIconFile)
	image, err = os.ReadFile(filepath.Clean(path))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("migration: folders: read icon of repo %s: %w", r.ID, err)
	}
	return image, nil
}
