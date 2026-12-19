package branchimport_test

import (
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

const (
	space     = "space-1"
	spaceRoot = "/work"
	repoPath  = "/work/app"
	repoKey   = "repo:/work/app"
	pending   = "thread-pending"
	main      = "main"
)

var errBoom = errors.New("boom")

func call(branchRow string) invocation.Call {
	return invocation.Call{SpaceID: space, SpaceRoot: spaceRoot, FolderKey: branchRow, PendingThreadID: pending}
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func pathOf(branch string) string {
	return filepath.Join(spaceRoot, ".spaces", strings.ReplaceAll(branch, "/", "-")+".1")
}

func worktreeKey(branch string) string {
	return owner.WorktreeKey(repoPath, pathOf(branch))
}

func TestNewReturnsAServiceOverItsDeps(t *testing.T) {
	if newWorld().service() == nil {
		t.Fatal("service is nil")
	}
}

func expect[T comparable](
	t *testing.T,
	what string,
	got T,
	want T,
) {
	t.Helper()
	if got != want {
		t.Fatalf("%s = %v, want %v", what, got, want)
	}
}

func expectDeep(
	t *testing.T,
	what string,
	got any,
	want any,
) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%s = %+v, want %+v", what, got, want)
	}
}

func requireKind(
	t *testing.T,
	err error,
	kind problem.ErrorKind,
) (message string) {
	t.Helper()
	var failure problem.Error
	if !errors.As(err, &failure) {
		t.Fatalf("err = %v, want a %s error", err, kind)
	}
	expect(t, "error kind", failure.Kind, kind)
	return failure.Message
}
