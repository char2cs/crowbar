package startup_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/startup"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

var errRefused = errors.New("refused")

type retirement struct {
	owner   extension.ID
	dropped []setting.Key
	retyped []setting.Key
	fail    error
}

func (r *retirement) Retire(
	_ context.Context,
	id extension.ID,
	dropped []setting.Key,
	retyped []setting.Key,
) error {
	r.owner, r.dropped, r.retyped = id, dropped, retyped
	return r.fail
}

type oldVersion struct {
	settings []registry.Setting
	unread   error
}

func (o oldVersion) offer(
	*registry.Record,
) (
	registry.Offer,
	error,
) {
	return offering(o.settings...), o.unread
}

func offering(
	settings ...registry.Setting,
) (
	offer registry.Offer,
) {
	offer.Entry.Contributions.Settings = settings
	return offer
}

func TestRetiringSparesAnUnreadableOldVersion(t *testing.T) {
	tests := []struct {
		name    string
		unread  error
		wantErr error
	}{
		{name: "a readable one is retired", wantErr: errRefused},
		{name: "an unreadable one has nothing to retire", unread: errors.New("gone")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			retiring := startup.Retiring(slog.New(slog.DiscardHandler), oldVersion{unread: tt.unread}.offer, &retirement{fail: errRefused})

			require.ErrorIs(t, retiring(t.Context(), enabled("a"), registry.Offer{}), tt.wantErr)
		})
	}
}

func TestRetiringNamesWhatTheNextVersionDropsAndWhatItRetypes(t *testing.T) {
	old := oldVersion{settings: []registry.Setting{{Key: "kept", Type: "string"}, {Key: "gone", Type: "string"}, {Key: "changed", Type: "string"}}}
	asked := &retirement{}
	retiring := startup.Retiring(slog.New(slog.DiscardHandler), old.offer, asked)

	err := retiring(t.Context(), enabled("a"), offering(
		registry.Setting{Key: "kept", Type: "string"}, registry.Setting{Key: "changed", Type: "boolean"}, registry.Setting{Key: "new", Type: "string"},
	))

	require.NoError(t, err)
	require.Equal(t, &retirement{owner: "a", dropped: []setting.Key{"gone"}, retyped: []setting.Key{"changed"}}, asked)
}
