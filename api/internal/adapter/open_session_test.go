package adapter

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gormdb "gorm.io/gorm"

	asynxModels "github.com/char2cs/asynx/models"
)

var (
	errClose  = errors.New("close failed")
	errOpen   = errors.New("open failed")
	errSecond = errors.New("second close failed")
)

type fakeCloser struct {
	err error
}

func (f fakeCloser) Close() error { return f.err }

type fakeStoreCloser struct {
	asynxModels.Store
	fakeCloser
}

type notACloserStore struct {
	asynxModels.Store
}

func failingClose() error {
	return errClose
}

func openString() (
	string,
	error,
) {
	return "value", nil
}

func openFails() (
	string,
	error,
) {
	return "", errOpen
}

func closeString(
	string,
) error {
	return nil
}

func closeSecond(
	string,
) error {
	return errSecond
}

func closeFirst(
	string,
) error {
	return errClose
}

func TestOpenSession_UnwindClosesInReverseAndJoinsErrors(t *testing.T) {
	o := openSession{}
	openOne(&o, "a", openString, closeFirst)
	openOne(&o, "b", openString, closeSecond)

	err := o.unwind()

	require.ErrorContains(t, err, "close b")
	require.ErrorContains(t, err, "close a")
	assert.Less(t, strings.Index(err.Error(), "close b"), strings.Index(err.Error(), "close a"))
	require.ErrorIs(t, err, errClose)
	require.ErrorIs(t, err, errSecond)
}

func TestOpenOne_StopsAfterTheFirstFailure(t *testing.T) {
	o := openSession{}

	openOne(&o, "a", openFails, closeString)
	got := openOne(&o, "b", openString, closeString)

	require.ErrorIs(t, o.err, errOpen)
	require.ErrorContains(t, o.err, "adapter: a")
	assert.Empty(t, got)
	assert.Empty(t, o.rollback)
}

func TestCloseEventStore(t *testing.T) {
	tests := []struct {
		name  string
		store asynxModels.Store
		want  error
	}{
		{name: "closer", store: fakeStoreCloser{}},
		{name: "closer error", store: fakeStoreCloser{fakeCloser: fakeCloser{err: errClose}}, want: errClose},
		{name: "not a closer", store: notACloserStore{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.ErrorIs(t, closeEventStore(tc.store), tc.want)
		})
	}
}

func TestCloseViewDB_ErrorOnInvalidConnPool(t *testing.T) {
	err := closeViewDB(&gormdb.DB{Config: &gormdb.Config{}})

	assert.ErrorContains(t, err, "db handle")
}
