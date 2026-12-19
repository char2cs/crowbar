package migration

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/domain/folder/style"
)

func repoStyle(
	r legacyRepository,
) (
	appearance style.Style,
) {
	return style.Style{
		Icon:      r.AvatarEmoji,
		TitleFrom: style.TitleFromLabel,
		Font:      style.FontMono,
		Label:     cmp.Or(r.Name, r.AvatarLabel, r.ID),
	}
}

func worktreeStyle(
	w legacyWorkspace,
) (
	appearance style.Style,
) {
	appearance = style.Style{TitleFrom: style.TitleFromThread, Label: cmp.Or(w.RefName, w.ID)}
	if w.Status == legacyStatusLocked {
		appearance.TitleFrom = style.TitleFromLabel
		appearance.Font = style.FontMono
	}
	return appearance
}

const legacyIconFile = "icon"

func repoImage(
	h home.Home,
	r legacyRepository,
) (
	image []byte,
	err error,
) {
	if r.AvatarEmoji != "" || !r.AvatarHasIcon {
		return nil, nil
	}
	path := filepath.Join(h.Root(), projectsDir, r.ProjectID, r.ID, legacyIconFile)
	image, err = os.ReadFile(filepath.Clean(path))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("migration: folders: read icon of repo %s: %w", r.ID, err)
	}
	return image, nil
}
