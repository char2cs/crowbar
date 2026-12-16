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
	if err = s.client.Call(ctx, http.MethodPost, fmt.Sprintf(foldersPathFormat, space), body, nil); err != nil {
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
	tree, err := s.tree(ctx, space)
	if err != nil {
		return err
	}
	retried := keys.target != ""
	if !retried {
		keys.target, _ = tree.firstOwned(subject.ID)
	}
	if keys.target == "" {
		return fmt.Errorf("delete folder in %s: %w", space, ErrNoOwnedFolder)
	}
	err = s.client.Call(ctx, http.MethodDelete, fmt.Sprintf(folderPathFormat, space, keys.target), nil, nil)
	var refused *HarnessCallError
	if retried && errors.As(err, &refused) && refused.Status == http.StatusNotFound {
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
	return s.client.Call(ctx, http.MethodPost, fmt.Sprintf(filesPathFormat, space), body, nil)
}
