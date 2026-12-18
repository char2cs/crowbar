package spy

import (
	engine "github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type FakeReads struct {
	Safe engine.SafeMode
}

func (FakeReads) Contributions() registry.Snapshot {
	return registry.Snapshot{Revision: 7, Entries: []registry.Entry{{ID: "bare", UIDigest: "d"}, RichEntry()}}
}

func (FakeReads) Catalogue() registry.Catalogue {
	return registry.Catalogue{Revision: 9}
}

func (f FakeReads) SafeMode() engine.SafeMode {
	return f.Safe
}
