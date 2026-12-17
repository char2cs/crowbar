package extkit

import (
	"context"
	"errors"
	"fmt"
	"net/http"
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

func (s *HarnessSession) createUserFolder(
	ctx context.Context,
	space string,
	folder string,
) (
	err error,
) {
	body := map[string]string{idKey: folder, nameKey: userFolderName}
	err = tolerate(s.client.Call(ctx, http.MethodPost, fmt.Sprintf(foldersPathFormat, space), body, nil), http.StatusConflict)
	if err != nil {
		return fmt.Errorf("create folder in %s: %w", space, err)
	}
	return nil
}

func deleteFolder(
	ctx context.Context,
	s *HarnessSession,
	subject RerunSubject,
	space string,
	keys *causeKeys,
) error {
	if keys.target == "" {
		return fmt.Errorf("delete folder in %s: %w", space, ErrNoOwnedFolder)
	}
	if subject.Remove != "" {
		return s.removeByOwner(ctx, subject, space, keys.target)
	}
	err := s.client.Call(ctx, http.MethodDelete, fmt.Sprintf(folderPathFormat, space, keys.target), nil, nil)
	return tolerate(err, http.StatusNotFound)
}

func tolerate(
	err error,
	status int,
) error {
	var refused *HarnessCallError
	if errors.As(err, &refused) && refused.Status == status {
		return nil
	}
	return err
}

func writeFile(
	ctx context.Context,
	s *HarnessSession,
	_ RerunSubject,
	space string,
	keys *causeKeys,
) error {
	body := map[string]string{pathKey: redeliverFilePrefix + keys.file + redeliverFileExtension, fileTypeKey: fileTypeFile}
	err := s.client.Call(ctx, http.MethodPost, fmt.Sprintf(filesPathFormat, space), body, nil)
	return tolerate(err, http.StatusConflict)
}

func (s *HarnessSession) removeByOwner(
	ctx context.Context,
	subject RerunSubject,
	space string,
	folder string,
) error {
	remove := HarnessAction{ID: subject.Remove, Origin: OriginUser, SpaceID: space, FolderID: folder}
	_, err := s.Act(ctx, subject.ID, remove)
	return tolerate(err, http.StatusNotFound)
}
