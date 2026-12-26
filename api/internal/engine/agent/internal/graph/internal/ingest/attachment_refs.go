package ingest

import (
	"context"
	"fmt"
	"path/filepath"
	"regexp"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port/blob"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/env"
)

const (
	attachmentNameCapture = `/([^/)\s]+)`
	logicalAttachmentsDir = "chats/%s/attachments/$1"
)

type attachmentRefs struct {
	paths env.Paths
	home  string
}

func NewAttachmentRefs(
	paths env.Paths,
	home string,
) blob.Refs {
	return attachmentRefs{paths: paths, home: home}
}

func (a attachmentRefs) RestoreDurableRefs(
	_ context.Context,
	threadID string,
	text string,
) (
	string,
	error,
) {
	prefix := filepath.ToSlash(a.paths.AttachmentsDir(a.home, threadID))
	pattern, err := regexp.Compile(regexp.QuoteMeta(prefix) + attachmentNameCapture)
	if err != nil {
		return "", fmt.Errorf("agent: restore attachment refs of %s: %w", threadID, err)
	}
	return pattern.ReplaceAllString(text, fmt.Sprintf(logicalAttachmentsDir, threadID)), nil
}
