package space_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/world"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/world/model"
	"github.com/char2cs/crowbar/api/tests/extkit/offon"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
)

func TestSeedSurfacesRefusedAction(t *testing.T) {
	ctx, sess, subj := fake.Subject(t, "")
	subj.Seed = []session.Action{{ID: "sample.refused", Origin: session.OriginUser}}
	require.Error(t, offon.OffOn(ctx, sess, subj))
}

func TestSeedRebindsFolderID(t *testing.T) {
	ctx, sess, subj := fake.Subject(t, "")
	subj.Seed = []session.Action{
		{ID: "sample.make", Values: json.RawMessage(`{"name":"first"}`), Origin: session.OriginUser},
		{ID: "sample.make", Values: json.RawMessage(`{"name":"{folder.id}"}`), Origin: session.OriginUser},
	}
	require.NoError(t, offon.OffOn(ctx, sess, subj))
	require.Contains(t, model.OwnerKeys(model.ReadState(t, sess)), "board-f2")
}

func TestSeedSubmitsFooterThroughThreadCreate(t *testing.T) {
	ctx, sess, subj := fake.Subject(t, "")
	subj.Seed = []session.Action{
		{ID: "sample.submit", Values: json.RawMessage(`{"name":"first"}`), Origin: session.OriginUser, Footer: true},
		{ID: "sample.make", Values: json.RawMessage(`{"name":"{folder.thread}"}`), Origin: session.OriginUser},
	}
	require.NoError(t, offon.OffOn(ctx, sess, subj))
	require.Contains(t, model.OwnerKeys(model.ReadState(t, sess)), "board-first")
}

func TestSeedRefusesFooterThatIsNotASubmit(t *testing.T) {
	ctx, sess, subj := fake.Subject(t, "")
	subj.Seed = []session.Action{{ID: "sample.make", Origin: session.OriginUser, Footer: true}}
	require.Error(t, offon.OffOn(ctx, sess, subj))
}

func TestMain(m *testing.M) {
	world.Main(m)
}
