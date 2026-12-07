package migration

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/paths/worktreepath"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func repoStyle(
	r domain.Repository,
) (
	style folder.Style,
) {
	return folder.Style{
		Icon:      r.AvatarEmoji,
		TitleFrom: folder.TitleFromLabel,
		Font:      folder.FontMono,
		Label:     cmp.Or(r.Name, r.AvatarLabel, r.ID),
	}
}

func worktreeStyle(
	w domain.Workspace,
) (
	style folder.Style,
) {
	style = folder.Style{TitleFrom: folder.TitleFromThread, Label: cmp.Or(w.Branch, w.ID)}
	if w.Status == domain.WorkspaceStatusLocked {
		style.TitleFrom = folder.TitleFromLabel
		style.Font = folder.FontMono
	}
	return style
}

func repoImage(
	h home.Home,
	r domain.Repository,
) (
	image []byte,
	err error,
) {
	if r.AvatarEmoji != "" || !r.AvatarHasIcon {
		return nil, nil
	}
	path := worktreepath.RepoIconPath(h.Root(), r.ProjectID, r.ID)
	image, err = os.ReadFile(filepath.Clean(path))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("migration: folders: read icon of repo %s: %w", r.ID, err)
	}
	return image, nil
}
