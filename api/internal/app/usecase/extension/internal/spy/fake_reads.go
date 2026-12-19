package spy

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

type FakeReads struct {
	Safe shape.SafeMode
}

func (FakeReads) Contributions() registry.Snapshot {
	return registry.Snapshot{Revision: 7, Entries: []registry.Entry{{ID: "bare", UIDigest: "d"}, RichEntry()}}
}

func (FakeReads) Catalogue() registry.Catalogue {
	return registry.Catalogue{Revision: 9}
}

func (f FakeReads) SafeMode() shape.SafeMode {
	return f.Safe
}
