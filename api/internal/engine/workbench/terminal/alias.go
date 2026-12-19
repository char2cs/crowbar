package terminal

import (
	"time"

	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/catalog"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/entry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/frame"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/palette"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/persist"
	profilerow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/store/profile"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/store/row"
	sessionrow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/store/session"
	themerow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/store/theme"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/wire"
)

const (
	FrameOutput   = frame.TagOutput
	FrameSnapshot = frame.TagSnapshot
)

type (
	Owner         = entry.Owner
	FolderSession = entry.FolderSession
	Limits        = ceiling.Limits
	Profile       = catalog.Profile
	ProfileReader = catalog.Reader
	ProfileWriter = catalog.Writer
	Theme         = palette.Theme
	ThemeStore    = palette.Source
	ScreenState   = domainterminal.ScreenState
	SessionStore  = persist.Store
	InputReader   = wire.Reader
	OutputWriter  = wire.Writer

	StoreProfile  = profilerow.Row
	StoreCommands = profilerow.Commands
	StoreTheme    = themerow.Row
	StoreSession  = sessionrow.Row

	StoreProfiles = profilerow.Profiles
	StoreThemes   = themerow.Themes
	StoreSessions = sessionrow.Sessions

	StoreFinder[T any]     = row.Finder[T]
	StoreWriter[T any]     = row.Writer[T]
	StoreRows[T any]       = row.Rows[T]
	StoreTx[T any]         = row.Tx[T]
	StoreAtomic[T any]     = row.Atomic[T]
	StoreAtomicRows[T any] = row.AtomicRows[T]
)

func DefaultLimits() Limits {
	return ceiling.DefaultLimits()
}

func NewStoreProfiles(
	rows StoreRows[StoreProfile],
) *StoreProfiles {
	return profilerow.NewProfiles(rows)
}

func NewStoreThemes(
	rows StoreRows[StoreTheme],
) *StoreThemes {
	return themerow.NewThemes(rows)
}

func NewStoreSessions(
	rows StoreAtomicRows[StoreSession],
	clock func() time.Time,
) *StoreSessions {
	return sessionrow.NewSessions(rows, clock)
}
