package redeliver

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/char2cs/crowbar/api/tests/extkit/manifest"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/session/client"
	"github.com/char2cs/crowbar/api/tests/extkit/space"
)

const (
	foldersPathFormat      = "/v1/spaces/%s/folders"
	folderPathFormat       = "/v1/spaces/%s/folders/%s"
	filesPathFormat        = "/v1/spaces/%s/files"
	userFolderName         = "extkit redeliver"
	fileTypeKey            = "type"
	fileTypeFile           = "file"
	redeliverFilePrefix    = "extkit-redeliver-"
	redeliverFileExtension = ".txt"
)

var ErrNoOwnedFolder = errors.New("extkit: the subject owns no folder in the seeded space")

func createUserFolder(
	ctx context.Context,
	s *session.Session,
	spaceID string,
	folder string,
) (
	err error,
) {
	body := map[string]string{space.IdKey: folder, space.NameKey: userFolderName}
	err = tolerate(s.Client().Call(ctx, http.MethodPost, fmt.Sprintf(foldersPathFormat, spaceID), body, nil), http.StatusConflict)
	if err != nil {
		return fmt.Errorf("create folder in %s: %w", spaceID, err)
	}
	return nil
}

func deleteFolder(
	ctx context.Context,
	s *session.Session,
	subj manifest.Subject,
	spaceID string,
	keys *causeKeys,
) error {
	if keys.target == "" {
		return fmt.Errorf("delete folder in %s: %w", spaceID, ErrNoOwnedFolder)
	}
	if subj.Remove != "" {
		return removeByOwner(ctx, s, subj, spaceID, keys.target)
	}
	err := s.Client().Call(ctx, http.MethodDelete, fmt.Sprintf(folderPathFormat, spaceID, keys.target), nil, nil)
	return tolerate(err, http.StatusNotFound)
}

func tolerate(
	err error,
	status int,
) error {
	var refused *client.CallError
	if errors.As(err, &refused) && refused.Status == status {
		return nil
	}
	return err
}

func writeFile(
	ctx context.Context,
	s *session.Session,
	_ manifest.Subject,
	spaceID string,
	keys *causeKeys,
) error {
	body := map[string]string{space.PathKey: redeliverFilePrefix + keys.file + redeliverFileExtension, fileTypeKey: fileTypeFile}
	err := s.Client().Call(ctx, http.MethodPost, fmt.Sprintf(filesPathFormat, spaceID), body, nil)
	return tolerate(err, http.StatusConflict)
}

func removeByOwner(
	ctx context.Context,
	s *session.Session,
	subj manifest.Subject,
	spaceID string,
	folder string,
) error {
	remove := session.Action{ID: subj.Remove, Origin: session.OriginUser, SpaceID: spaceID, FolderID: folder}
	_, err := s.Act(ctx, subj.ID, remove)
	return tolerate(err, http.StatusNotFound)
}
