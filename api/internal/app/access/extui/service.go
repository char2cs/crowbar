package extui

import (
	"errors"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/internal/app/access/extui/internal/port"
	"github.com/char2cs/crowbar/api/internal/app/model/extuiview"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	uiPrefix       = "ui/"
	offMessage     = "%s is off"
	undeclaredFile = "ui file %s is not in the manifest of %s"
	openFailure    = "extui: open %s/%s: %w"
	digestFailure  = "extui: digest of %s: %w"
	statFailure    = "extui: stat %s/%s: %w"
)

type service struct {
	bundles  Bundles
	actions  port.Actions
	presence Presence
	spaces   port.Spaces
	folders  port.Folders
	holds    port.Holds
}

func New(
	bundles Bundles,
	actions port.Actions,
	presence Presence,
	spaces port.Spaces,
	folders port.Folders,
	holds port.Holds,
) Access {
	return &service{bundles: bundles, actions: actions, presence: presence, spaces: spaces, folders: folders, holds: holds}
}

func (a *service) File(
	id extension.ID,
	rel string,
) (
	file extuiview.File,
	err error,
) {
	if err = a.requireOn(id); err != nil {
		return file, err
	}
	digests, err := a.bundles.UIDigest(id)
	if err != nil {
		return file, fmt.Errorf(digestFailure, id, err)
	}
	digest, declared := digests[uiPrefix+rel]
	if !declared {
		return file, problem.New(problem.NotFound, fmt.Sprintf(undeclaredFile, rel, id))
	}
	opened, err := a.bundles.Open(id, rel)
	if err != nil {
		return file, fmt.Errorf(openFailure, id, rel, err)
	}
	info, err := opened.Stat()
	if err != nil {
		return file, errors.Join(fmt.Errorf(statFailure, id, rel, err), opened.Close())
	}
	return extuiview.File{Digest: digest, Size: info.Size(), Body: opened}, nil
}

func (a *service) requireOn(
	id extension.ID,
) error {
	name, enabled := a.presence.Display(id)
	if enabled {
		return nil
	}
	return problem.New(problem.Unavailable, fmt.Sprintf(offMessage, labelOf(name, id)))
}

func labelOf(
	name string,
	id extension.ID,
) string {
	if strings.TrimSpace(name) == "" {
		return id.String()
	}
	return name
}
