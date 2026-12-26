package watching_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

func TestRegistry_FactsReissueChangedPatterns(t *testing.T) {
	changed := []watched{{key: "k1", patterns: []string{"dist"}}, {key: "k2", patterns: []string{"dist"}}}
	tests := []struct {
		name  string
		fact  event.Name
		space string
		want  []watched
		reads []string
	}{
		{"folder created", event.FolderCreated, spaceOne, changed, []string{spaceOne}},
		{"folder changed", event.FolderChanged, spaceOne, changed, []string{spaceOne}},
		{"folder deleted", event.FolderDeleted, spaceOne, changed, []string{spaceOne}},
		{"folder of a space without views", event.FolderChanged, "s3", nil, nil},
		{"extension activated", event.ExtensionActivated, "", append(changed, watched{key: "k3", patterns: []string{"out"}}), []string{spaceOne, spaceTwo}},
		{"extension changed", event.ExtensionChanged, "", append(changed, watched{key: "k3", patterns: []string{"out"}}), []string{spaceOne, spaceTwo}},
		{"an unrelated fact", event.SettingChanged, spaceOne, nil, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := started(t)
			r.watch(t, "k1", spaceOne)
			r.watch(t, "k2", spaceOne)
			r.watch(t, "k3", spaceTwo)
			r.forget()
			r.folders.ignore(spaceOne, "dist")
			r.folders.ignore(spaceTwo, "out")

			require.NoError(t, r.deliver(t, tc.fact, tc.space))

			assert.Equal(t, tc.want, r.watcher.calls)
			assert.Equal(t, tc.reads, r.folders.reads)
		})
	}
}

func TestRegistry_FactsLeaveUnchangedAndDroppedPatterns(t *testing.T) {
	r := started(t)
	r.folders.ignore(spaceOne, "dist")
	r.watch(t, "k1", spaceOne)
	r.forget()

	require.NoError(t, r.deliver(t, event.FolderChanged, spaceOne))
	assert.Empty(t, r.watcher.calls)

	delete(r.folders.sources, spaceOne)
	require.NoError(t, r.deliver(t, event.FolderChanged, spaceOne))
	assert.Equal(t, []watched{{key: "k1"}}, r.watcher.calls)
}

func TestRegistry_AFailedReissueLeavesTheOthersAndIsTriedAgain(t *testing.T) {
	r := started(t)
	r.watch(t, "k1", spaceOne)
	r.watch(t, "k2", spaceOne)
	r.forget()
	r.folders.ignore(spaceOne, "dist")
	r.watcher.failures["k1"] = errBoom

	require.ErrorIs(t, r.deliver(t, event.FolderChanged, spaceOne), errBoom)
	assert.Len(t, r.watcher.calls, 2)

	r.forget()
	delete(r.watcher.failures, "k1")
	require.NoError(t, r.deliver(t, event.FolderChanged, spaceOne))
	assert.Equal(t, []watched{{key: "k1", patterns: []string{"dist"}}}, r.watcher.calls)
}

func TestRegistry_AFailedReissueIsTriedAgainWhenThePatternsChangeBack(t *testing.T) {
	r := started(t)
	r.watch(t, "k1", spaceOne)
	r.folders.ignore(spaceOne, "dist")
	r.watcher.failures["k1"] = errBoom
	require.ErrorIs(t, r.deliver(t, event.FolderChanged, spaceOne), errBoom)
	r.forget()
	delete(r.watcher.failures, "k1")
	delete(r.folders.sources, spaceOne)

	require.NoError(t, r.deliver(t, event.FolderChanged, spaceOne))
	require.NoError(t, r.deliver(t, event.FolderChanged, spaceOne))

	assert.Equal(t, []watched{{key: "k1"}}, r.watcher.calls)
}

func TestRegistry_UnreadablePatternsFailTheFact(t *testing.T) {
	r := started(t)
	r.watch(t, "k1", spaceOne)
	r.watch(t, "k3", spaceTwo)
	r.forget()
	r.folders.err = errBoom

	require.ErrorIs(t, r.deliver(t, event.ExtensionChanged, ""), errBoom)
	assert.Equal(t, []string{spaceOne, spaceTwo}, r.folders.reads)
	assert.Empty(t, r.watcher.calls)
}
