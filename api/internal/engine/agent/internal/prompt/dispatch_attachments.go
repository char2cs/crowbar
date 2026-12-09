package prompt

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/char2cs/crowbar/api/internal/core/paths/worktreepath"
)

var attachmentRefPattern = regexp.MustCompile(`\]\((chats/([^/\s)]+)/attachments/([^/)\s]+))\)`)

type attachmentRef struct {
	logical  string
	fileName string
}

func findAttachmentRefs(
	threadID string,
	text string,
) (
	refs []attachmentRef,
) {
	for _, match := range attachmentRefPattern.FindAllStringSubmatch(text, -1) {
		if match[2] != threadID {
			continue
		}
		refs = append(refs, attachmentRef{logical: match[1], fileName: match[3]})
	}
	return refs
}

func materializeAttachments(
	crowbarHome string,
	threadID string,
	text string,
) string {
	refs := findAttachmentRefs(threadID, text)
	durableDir := worktreepath.AttachmentsDir(crowbarHome, threadID)
	out := text
	done := make(map[string]bool, len(refs))
	for _, ref := range refs {
		if done[ref.logical] {
			continue
		}
		done[ref.logical] = true
		out = replaceWithStored(out, ref, durableDir)
	}
	return out
}

func replaceWithStored(
	text string,
	ref attachmentRef,
	durableDir string,
) string {
	if filepath.Base(ref.fileName) != ref.fileName {
		return text
	}
	dest := filepath.Join(durableDir, ref.fileName)
	if _, err := os.Stat(dest); err != nil {
		return text
	}
	return strings.ReplaceAll(text, ref.logical, filepath.ToSlash(dest))
}

func (p *Prompt) dispatchText(
	threadID string,
	text string,
) (
	string,
	error,
) {
	home, err := p.deps.Homes.Home()
	if err != nil {
		return "", fmt.Errorf("prompt: send: home: %w", err)
	}
	return materializeAttachments(home, threadID, text), nil
}
