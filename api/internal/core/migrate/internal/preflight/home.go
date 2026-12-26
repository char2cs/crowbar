package preflight

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/catalog"
	"github.com/char2cs/crowbar/api/internal/core/migrate/halt"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/durable"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ledger"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/outcome"
)

const (
	projectsDirName = "projects"
	chatsDirName    = "chats"
)

func Unused(
	h home.Home,
) bool {
	traces := []string{
		h.LayoutFile(), ledger.Path(h), h.State(),
		filepath.Join(h.Root(), projectsDirName), filepath.Join(h.Root(), chatsDirName),
	}
	return !slices.ContainsFunc(traces, mayExist)
}

func mayExist(
	path string,
) bool {
	_, err := os.Lstat(path)
	return !errors.Is(err, fs.ErrNotExist)
}

func Home(
	h home.Home,
	cat *catalog.Catalog,
) Read {
	current, err := durable.ReadLayout(h)
	if err != nil {
		return Read{Refusal: &Refusal{halt.LayoutUnreadable, err.Error()}}
	}
	if known := cat.Known(); current > known {
		return Read{Layout: current, Refusal: &Refusal{halt.LayoutNewer, fmt.Sprintf(
			"this home is at layout %d but this Crowbar only knows layout %d: run a newer Crowbar", current, known,
		)}}
	}
	records, err := ledger.Read(ledger.Path(h))
	if err != nil {
		return Read{Layout: current, Refusal: &Refusal{halt.LedgerCorrupt, err.Error()}}
	}
	return Read{Layout: current, View: outcome.Of(records)}
}
