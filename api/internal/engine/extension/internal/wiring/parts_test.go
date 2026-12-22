package wiring_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/gate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/wiring"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/wire"
)

var errOff = errors.New("off")

func offParts() wiring.Parts {
	return wiring.Parts{Gate: gate.New(
		func(extension.ID) bool { return false },
		func(extension.ID) error { return errOff },
	)}
}

func TestEveryWriteImportsAreWiredThroughTheGate(t *testing.T) {
	ports := wire.Ports{Registry: registry.New(nil, nil, nil)}

	wired := wiring.Imports(ports, offParts(), wiring.Cover(ports))

	writes := map[string]error{
		"status":     wired.Status.Replace(t.Context(), "demo", nil),
		"ignore":     wired.Folders.Ignore.SetIgnorePatterns(t.Context(), "demo", "space", "key", nil),
		"constraint": wired.Constraints.Store.Clear(t.Context(), "demo", "folder"),
		"decoration": wired.Decorations.Store.Clear(t.Context(), subject.Key{Owner: "demo"}),
	}
	_, started := wired.Operations.Starter.Start(t.Context(), "demo", "space", "demo.job", "job", "", "", event.UserOrigin())
	writes["operation"] = started
	for name, err := range writes {
		require.ErrorIs(t, err, errOff, name)
	}
}
