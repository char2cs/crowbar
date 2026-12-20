package bundle

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/version"
)

const GitID = extension.ID("git")

type Unpacker interface {
	Staging
	Intake
	version.Catalog
	version.Rotation
	version.Removal
	version.Reader
}

func NewUnpacker(
	home string,
	specs unpack.SpecReader,
	compiler unpack.Compiler,
) Unpacker {
	return &packages{Versions: version.New(home), home: home, specs: specs, compiler: compiler, admit: refuseReserved}
}

func NewBundledUnpacker(
	home string,
	specs unpack.SpecReader,
	compiler unpack.Compiler,
) Unpacker {
	return &packages{Versions: version.New(home), home: home, specs: specs, compiler: compiler, admit: requireReserved}
}
