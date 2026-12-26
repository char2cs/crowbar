package setting_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/repository/setting"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

type emitted struct {
	Name    event.Name `json:"name"`
	Target  string     `json:"target"`
	Space   string     `json:"space"`
	Payload struct {
		Key   string `json:"key"`
		Space string `json:"space"`
		Value string `json:"value"`
	} `json:"payload"`
}

func newRepos(
	t *testing.T,
) (
	settings *setting.Values,
	extensions *setting.ExtensionSettings,
	db *gorm.DB,
) {
	t.Helper()
	var err error
	db, err = sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	settings, extensions, err = setting.New(context.Background(), db)
	require.NoError(t, err)
	return settings, extensions, db
}

func value(
	key string,
	space string,
	raw string,
) domainsetting.Value {
	return domainsetting.Value{Key: domainsetting.Key(key), Space: space, Raw: raw}
}

func facts(
	t *testing.T,
	db *gorm.DB,
) (
	out []emitted,
) {
	t.Helper()
	box, err := outbox.New(context.Background(), db)
	require.NoError(t, err)
	entries, err := box.ReadFrom(context.Background(), 0, 100)
	require.NoError(t, err)
	for _, e := range entries {
		var f emitted
		require.NoError(t, json.Unmarshal(e.Fact, &f))
		out = append(out, f)
	}
	return out
}

func TestSetThenGet(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		write []domainsetting.Value
		key   string
		space string
		want  *string
	}{
		{"global", []domainsetting.Value{value("git.a", "", "1")}, "git.a", "", ptr("1")},
		{"space scoped", []domainsetting.Value{value("git.a", "s1", "2")}, "git.a", "s1", ptr("2")},
		{"scopes are distinct", []domainsetting.Value{value("git.a", "", "g"), value("git.a", "s1", "s")}, "git.a", "", ptr("g")},
		{"other space is empty", []domainsetting.Value{value("git.a", "s1", "s")}, "git.a", "s2", nil},
		{"missing", nil, "git.a", "", nil},
		{"overwrite", []domainsetting.Value{value("git.a", "", "1"), value("git.a", "", "2")}, "git.a", "", ptr("2")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			repo, _, _ := newRepos(t)
			ctx := context.Background()
			writeAll(t, repo, tc.write)

			got, err := repo.Get(ctx, domainsetting.Key(tc.key), tc.space)

			require.NoError(t, err)
			assertValue(t, tc.want, got)
		})
	}
}

func TestSetEmitsSettingChangedWithValue(t *testing.T) {
	t.Parallel()

	writer, _, db := newRepos(t)
	ctx := context.Background()

	require.NoError(t, writer.Set(ctx, value("git.a", "s1", "on")))

	got := facts(t, db)
	require.Len(t, got, 1)
	assert.Equal(t, event.SettingChanged, got[0].Name)
	assert.Equal(t, "git.a", got[0].Target)
	assert.Equal(t, "s1", got[0].Space)
	assert.Equal(t, "git.a", got[0].Payload.Key)
	assert.Equal(t, "s1", got[0].Payload.Space)
	assert.Equal(t, "on", got[0].Payload.Value)
}

func TestSetEmitsNothingWhenValueUnchanged(t *testing.T) {
	t.Parallel()

	writer, _, db := newRepos(t)
	ctx := context.Background()
	require.NoError(t, writer.Set(ctx, value("git.a", "", "1")))
	require.NoError(t, writer.Set(ctx, value("git.a", "", "1")))
	require.NoError(t, writer.Set(ctx, value("git.a", "", "2")))

	got := facts(t, db)

	require.Len(t, got, 2)
	assert.Equal(t, "1", got[0].Payload.Value)
	assert.Equal(t, "2", got[1].Payload.Value)
}

func TestListByPrefix(t *testing.T) {
	t.Parallel()

	repo, _, _ := newRepos(t)
	ctx := context.Background()
	writeAll(t, repo, []domainsetting.Value{
		value("git.b", "", "1"),
		value("git.a", "s1", "2"),
		value("git.a", "", "3"),
		value("git2.a", "", "4"),
		value("core.theme", "", "5"),
	})
	tests := []struct {
		name string
		id   extension.ID
		want []string
	}{
		{"extension", "git", []string{"3", "1", "2"}},
		{"sibling prefix", "git2", []string{"4"}},
		{"core", "core", []string{"5"}},
		{"none", "other", []string{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := repo.ListByPrefix(ctx, tc.id)

			require.NoError(t, err)
			assert.Equal(t, tc.want, raws(got))
		})
	}
}

func TestDeleteRemovesEveryScopeOfKeyOnly(t *testing.T) {
	t.Parallel()

	repo, _, _ := newRepos(t)
	ctx := context.Background()
	writeAll(t, repo, []domainsetting.Value{
		value("git.a", "", "1"),
		value("git.a", "s1", "2"),
		value("git.b", "", "3"),
	})

	require.NoError(t, repo.Delete(ctx, "git.a"))

	left, err := repo.ListByPrefix(ctx, "git")
	require.NoError(t, err)
	require.Len(t, left, 1)
	assert.Equal(t, domainsetting.Key("git.b"), left[0].Key)
}

func TestDeleteMissingKeyIsNoop(t *testing.T) {
	t.Parallel()

	writer, _, _ := newRepos(t)

	require.NoError(t, writer.Delete(context.Background(), "git.a"))
}

func ptr(s string) *string { return &s }

func writeAll(
	t *testing.T,
	repo *setting.Values,
	values []domainsetting.Value,
) {
	t.Helper()
	for _, v := range values {
		require.NoError(t, repo.Set(context.Background(), v))
	}
}

func raws(
	values []domainsetting.Value,
) (
	out []string,
) {
	out = make([]string, 0, len(values))
	for _, v := range values {
		out = append(out, v.Raw)
	}
	return out
}

func assertValue(
	t *testing.T,
	want *string,
	got *domainsetting.Value,
) {
	t.Helper()
	if want == nil {
		assert.Nil(t, got)
		return
	}
	require.NotNil(t, got)
	assert.Equal(t, *want, got.Raw)
}

func TestSetOfAResetMarkerEmitsNothing(t *testing.T) {
	t.Parallel()

	repo, _, db := newRepos(t)
	ctx := context.Background()
	require.NoError(t, repo.Set(ctx, value("git.a", "s1", "1")))
	before := len(facts(t, db))

	require.NoError(t, repo.Set(ctx, domainsetting.Value{Key: "git.a", Space: "s1", Reset: true}))

	assert.Len(t, facts(t, db), before)
	stored, err := repo.Get(ctx, "git.a", "s1")
	require.NoError(t, err)
	require.True(t, stored.Reset)
}
