package extension_test

import (
	"context"
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func TestImportPorts_EveryImportIsBound(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	_, err := r.ext.Action(context.Background(), demoID, "demo.act", domain.UserOrigin(), inSpaceOne(), "{}")
	require.NoError(t, err)
	require.Len(t, r.guest.hosts, 1)
	imports := reflect.ValueOf(r.guest.hosts[0])

	for i := range imports.NumField() {
		t.Run(imports.Type().Field(i).Name, func(t *testing.T) {
			require.False(t, imports.Field(i).IsNil())
		})
	}
}
