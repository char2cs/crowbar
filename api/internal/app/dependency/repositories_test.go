package dependency_test

import (
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter"
	"github.com/char2cs/crowbar/api/internal/app/dependency"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewRepositories_OpensEveryRepository(t *testing.T) {
	repos := newRepositories(t)

	assertWired(t, reflectOf(repos), "Repositories")
	spaces, err := repos.Space.Reader.List(t.Context())
	require.NoError(t, err)
	assert.Empty(t, spaces)
}

func TestRepositories_CloseIsRepeatable(t *testing.T) {
	repos := newRepositories(t)

	assert.NotPanics(t, func() {
		repos.Close()
		repos.Close()
	})
}

type wallClock struct{}

func (wallClock) Now() time.Time {
	return time.Now()
}

func (wallClock) After(
	d time.Duration,
) <-chan time.Time {
	return time.After(d)
}

func newRepositories(
	t *testing.T,
) *dependency.Repositories {
	t.Helper()
	adapters, err := adapter.New(adapter.WithHomeDir(t.TempDir()))
	require.NoError(t, err)
	t.Cleanup(func() { _ = adapters.Close() })
	repos, err := dependency.NewRepositories(t.Context(), adapters, wallClock{})
	require.NoError(t, err)
	t.Cleanup(repos.Close)
	return repos
}

func reflectOf(
	v any,
) reflect.Value {
	return reflect.Indirect(reflect.ValueOf(v))
}

func assertWired(
	t *testing.T,
	value reflect.Value,
	path string,
) {
	t.Helper()
	nilable := []reflect.Kind{reflect.Pointer, reflect.Interface, reflect.Func, reflect.Map, reflect.Slice}
	if slices.Contains(nilable, value.Kind()) {
		assert.False(t, value.IsNil(), path)
		return
	}
	if value.Kind() != reflect.Struct {
		return
	}
	for i := range value.NumField() {
		assertWired(t, value.Field(i), path+"."+value.Type().Field(i).Name)
	}
}
