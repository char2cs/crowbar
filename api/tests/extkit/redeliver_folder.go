package extkit

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/google/uuid"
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
) (
	folder string,
	err error,
) {
	folder = uuid.NewString()
	body := map[string]string{idKey: folder, nameKey: userFolderName}
	if err = s.client.Call(ctx, http.MethodPost, fmt.Sprintf(foldersPathFormat, space), body, nil); err != nil {
		return "", fmt.Errorf("create folder in %s: %w", space, err)
	}
	return folder, nil
}

func deleteFolder(
	ctx context.Context,
	s *HarnessSession,
	subject RerunSubject,
	space string,
) error {
	tree, err := s.tree(ctx, space)
	if err != nil {
		return err
	}
	folder, _ := tree.firstOwned(subject.ID)
	if folder == "" {
		return fmt.Errorf("delete folder in %s: %w", space, ErrNoOwnedFolder)
	}
	return s.client.Call(ctx, http.MethodDelete, fmt.Sprintf(folderPathFormat, space, folder), nil, nil)
}

func writeFile(
	ctx context.Context,
	s *HarnessSession,
	_ RerunSubject,
	space string,
) error {
	body := map[string]string{pathKey: redeliverFilePrefix + uuid.NewString() + redeliverFileExtension, fileTypeKey: fileTypeFile}
	return s.client.Call(ctx, http.MethodPost, fmt.Sprintf(filesPathFormat, space), body, nil)
}
