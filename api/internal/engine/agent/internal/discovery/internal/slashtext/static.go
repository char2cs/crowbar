package slashtext

import (
	"bufio"
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"log/slog"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/capture"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

const (
	maxCommandFileBytes = 64 << 10
	staticIDHashBytes   = 8
	staticIDSeparator   = "\x00"
	markdownSuffix      = ".md"
	frontMatterDelim    = "---"
)

func StaticItems(
	sc *descriptor.SlashCatalogSpec,
	cwd string,
) (
	items []model.SlashCatalogItem,
) {
	items = make([]model.SlashCatalogItem, 0, len(sc.Builtins))
	for _, b := range sc.Builtins {
		item := staticItem(model.CatalogItemKindBuiltin, b.Name, b.Description, "")
		item.Terminal = b.Terminal
		items = append(items, item)
	}
	root, err := os.OpenRoot(cwd)
	if err != nil {
		return items
	}
	defer closeRead(root)
	for _, dir := range sc.Workspace {
		items = append(items, workspaceItems(root, dir)...)
	}
	return items
}

func workspaceItems(
	root *os.Root,
	dir descriptor.CatalogWorkspaceDir,
) (
	items []model.SlashCatalogItem,
) {
	names := dirNames(root, dir.Dir)
	items = make([]model.SlashCatalogItem, 0, len(names))
	for _, name := range names {
		kind, file, stem, ok := workspaceEntry(dir, name)
		if !ok {
			continue
		}
		meta, ok := readMeta(root, file)
		if !ok {
			continue
		}
		items = append(items, staticItem(kind, cmp.Or(meta.Name, stem), meta.Description, dir.Source))
	}
	return items
}

func workspaceEntry(
	dir descriptor.CatalogWorkspaceDir,
	name string,
) (
	kind string,
	file string,
	stem string,
	ok bool,
) {
	if dir.Entry != "" {
		return model.CatalogItemKindSkill, path.Join(dir.Dir, name, dir.Entry), name, true
	}
	if !strings.HasSuffix(name, markdownSuffix) {
		return "", "", "", false
	}
	return model.CatalogItemKindCommand, path.Join(dir.Dir, name), strings.TrimSuffix(name, markdownSuffix), true
}

func dirNames(
	root *os.Root,
	dir string,
) (
	names []string,
) {
	f, err := root.Open(dir)
	if err != nil {
		return nil
	}
	defer closeRead(f)
	names, err = f.Readdirnames(descriptor.MaxCatalogItems)
	if err != nil && len(names) == 0 {
		return nil
	}
	slices.Sort(names)
	return names
}

func readMeta(
	root *os.Root,
	file string,
) (
	meta capture.SlashCommandMeta,
	ok bool,
) {
	f, err := root.Open(file)
	if err != nil {
		return capture.SlashCommandMeta{}, false
	}
	defer closeRead(f)
	if info, statErr := f.Stat(); statErr != nil || !info.Mode().IsRegular() {
		return capture.SlashCommandMeta{}, false
	}
	scanner := bufio.NewScanner(io.LimitReader(f, maxCommandFileBytes))
	inFront := false
	for line := 0; scanner.Scan(); line++ {
		text := strings.TrimSpace(scanner.Text())
		switch {
		case line == 0 && text == frontMatterDelim:
			inFront = true
		case inFront && text == frontMatterDelim:
			inFront = false
		case inFront:
			meta.FrontField(text)
		case meta.Description == "" && text != "":
			meta.Description = strings.TrimSpace(strings.TrimLeft(text, "#"))
			return meta, true
		}
	}
	return meta, true
}

func staticItem(
	kind string,
	name string,
	description string,
	source string,
) (
	item model.SlashCatalogItem,
) {
	name = truncateRunes(StripComposerControls(strings.TrimSpace(name)), maxLabelRunes)
	insert := "/" + name + " "
	hash := sha256.Sum256([]byte(kind + staticIDSeparator + source + staticIDSeparator + insert))
	return model.SlashCatalogItem{
		ID:          kind + "-" + hex.EncodeToString(hash[:staticIDHashBytes]),
		Kind:        kind,
		Label:       "/" + name,
		Description: redact(TruncateBytes(StripControls(description), maxDescriptionByte)),
		InsertText:  insert,
		Source:      NormalizeSource(source),
	}
}

func closeRead(c io.Closer) {
	if err := c.Close(); err != nil {
		slog.Debug("agents: catalog: close a workspace command file", "err", err)
	}
}
