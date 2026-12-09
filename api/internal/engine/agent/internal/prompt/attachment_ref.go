package prompt

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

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
	for _, match := range regexp.MustCompile(`\]\((chats/([^/\s)]+)/attachments/([^/)\s]+))\)`).FindAllStringSubmatch(text, -1) {
		if match[2] != threadID {
			continue
		}
		refs = append(refs, attachmentRef{logical: match[1], fileName: match[3]})
	}
	return refs
}

func materializeAttachments(
	durableDir string,
	threadID string,
	text string,
) string {
	refs := findAttachmentRefs(threadID, text)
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
	return materializeAttachments(p.deps.Paths.AttachmentsDir(home, threadID), threadID, text), nil
}
