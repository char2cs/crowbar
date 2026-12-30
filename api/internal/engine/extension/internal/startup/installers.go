package startup

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/seed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
)

func Installers(
	home string,
	specs unpack.SpecReader,
	compiler unpack.Compiler,
) func(
	listed extension.ID,
) seed.Installer {
	return func(
		listed extension.ID,
	) seed.Installer {
		return bundle.NewBundledUnpacker(home, specs, compiler, listed)
	}
}
