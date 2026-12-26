package catalog

import (
	"path"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/catalog"
)

func CheckCatalogStatic(d *spec.Descriptor) error {
	sc := d.Presentation.SlashCatalog
	if sc == nil {
		return nil
	}
	for i, b := range sc.Builtins {
		if b.Name == "" || strings.ContainsAny(b.Name, "/ \t\r\n") {
			return text.Invalid(d.ID, "presentation.slash_catalog.builtins[%d].name must be a bare command name", i)
		}
	}
	for i, w := range sc.Workspace {
		if err := checkWorkspaceDir(d.ID, i, w); err != nil {
			return err
		}
	}
	return nil
}

func checkWorkspaceDir(
	id string,
	i int,
	w catalog.WorkspaceDir,
) error {
	if unusableWorkspaceDir(w.Dir) {
		return text.Invalid(id, "presentation.slash_catalog.workspace[%d].dir must be a clean relative path", i)
	}
	if w.Entry != "" && path.Base(w.Entry) != w.Entry {
		return text.Invalid(id, "presentation.slash_catalog.workspace[%d].entry must be a file name", i)
	}
	return nil
}

func unusableWorkspaceDir(dir string) bool {
	if dir == "" || path.IsAbs(dir) {
		return true
	}
	return path.Clean(dir) != dir || strings.HasPrefix(dir, "..")
}
