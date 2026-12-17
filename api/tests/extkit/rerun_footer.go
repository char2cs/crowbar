package extkit

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/google/uuid"
)

const footersKey = "footers"

type footerSubmit struct {
	Ext    string          `json:"ext"`
	Submit string          `json:"submit"`
	Values json.RawMessage `json:"values,omitempty"`
}

func (s *HarnessSession) seedFooter(
	ctx context.Context,
	extension string,
	seed HarnessAction,
	bound map[string]string,
) (
	err error,
) {
	thread := uuid.NewString()
	body := map[string]any{
		idKey:      thread,
		surfaceKey: surfaceChat,
		footersKey: []footerSubmit{{Ext: extension, Submit: seed.ID, Values: seed.Values}},
	}
	if seed.FolderID != "" {
		body[folderKey] = seed.FolderID
	}
	path := fmt.Sprintf(threadsPathFormat, seed.SpaceID)
	if err = s.client.Call(ctx, http.MethodPost, path, body, nil); err != nil {
		return fmt.Errorf("submit %s of %s: %w", seed.ID, extension, err)
	}
	tree, err := s.settled(ctx, seed.SpaceID)
	if err != nil {
		return err
	}
	rebindFolder(bound, tree, extension)
	bound[tokenFolderTid] = thread
	for _, placement := range tree.Threads {
		if placement.Thread == thread {
			bound[tokenFolderID] = placement.Folder
		}
	}
	return nil
}
