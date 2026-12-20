package host_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/rig/host"
)

func TestNamesHandsOutTheQueueInOrder(t *testing.T) {
	names := &host.Names{Queue: []string{"aaaa1111", "bbbb2222"}}
	if first, second := names.Short(), names.Short(); first != "aaaa1111" || second != "bbbb2222" {
		t.Fatalf("names = %q, %q", first, second)
	}
	if len(names.Queue) != 0 {
		t.Fatalf("queue = %v", names.Queue)
	}
}
