package family_test

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/family"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/identity"
)

const (
	waitsForItsChild = `set -m; (read line < "$1") & echo $! > "$2"; wait`
	leavesItsChild   = `set -m; (read line < "$1") & echo $! > "$2"`
)

type tree struct {
	cmd    *exec.Cmd
	leader identity.Process
	child  int
}

func fifo(
	t *testing.T,
	name string,
) (
	path string,
) {
	t.Helper()
	path = filepath.Join(t.TempDir(), name)
	require.NoError(t, syscall.Mkfifo(path, 0o600))
	return path
}

func told(
	t *testing.T,
	path string,
) (
	pid int,
) {
	t.Helper()
	file, err := os.Open(path)
	require.NoError(t, err)
	defer func() { assert.NoError(t, file.Close()) }()
	line, err := bufio.NewReader(file).ReadString('\n')
	require.NoError(t, err)
	pid, err = strconv.Atoi(strings.TrimSpace(line))
	require.NoError(t, err)
	return pid
}

func planted(
	t *testing.T,
	script string,
) (
	grown tree,
) {
	t.Helper()
	hold, ready := fifo(t, "hold"), fifo(t, "ready")
	cmd := exec.CommandContext(t.Context(), "bash", "-c", script, "bash", hold, ready)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	require.NoError(t, cmd.Start())
	leader, alive, err := identity.Capture(cmd.Process.Pid)
	require.NoError(t, err)
	require.True(t, alive)
	child := told(t, ready)
	t.Cleanup(func() {
		_ = syscall.Kill(child, syscall.SIGKILL)
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
	})
	return tree{cmd: cmd, leader: leader, child: child}
}

func members(
	t *testing.T,
	leader identity.Process,
) (
	pids []int,
) {
	t.Helper()
	found, err := family.Members(leader)
	require.NoError(t, err)
	return pidsOf(found)
}

func pidsOf(
	found []identity.Process,
) (
	pids []int,
) {
	for _, each := range found {
		pids = append(pids, each.Group)
	}
	slices.Sort(pids)
	return pids
}

func TestFamily_FindsAChildInAGroupOfItsOwn(t *testing.T) {
	grown := planted(t, waitsForItsChild)

	found := members(t, grown.leader)

	assert.Contains(t, found, grown.leader.Group)
	assert.Contains(t, found, grown.child)
	group, err := syscall.Getpgid(grown.child)
	require.NoError(t, err)
	assert.NotEqual(t, grown.leader.Group, group)
}

func TestFamily_FindsWhatAnEndedLeaderLeft(t *testing.T) {
	grown := planted(t, leavesItsChild)
	require.NoError(t, grown.cmd.Wait())

	assert.Equal(t, []int{grown.child}, members(t, grown.leader))
}

func TestFamily_NeverGoesByNumberAlone(t *testing.T) {
	grown := planted(t, waitsForItsChild)
	tests := []struct {
		name   string
		change func(identity.Process) identity.Process
	}{
		{"the number belongs to a later process", func(p identity.Process) identity.Process {
			p.Start = "1"
			return p
		}},
		{"the computer has started again since", func(p identity.Process) identity.Process {
			p.Boot = "another"
			return p
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Empty(t, members(t, tt.change(grown.leader)))
		})
	}
}

func TestFamily_LeavesOutWhatStartedBeforeTheLeader(t *testing.T) {
	grown := planted(t, leavesItsChild)
	require.NoError(t, grown.cmd.Wait())
	later := grown.leader
	later.Start = "999999999999999999"

	assert.Empty(t, members(t, later))
}

const childInASessionOfItsOwn = `perl -MPOSIX -e 'POSIX::setsid(); exec "bash", "-c", q{echo $$ > "$2"; read line < "$1"}, "bash", @ARGV' "$1" "$2" & wait`

func TestFamily_KeepsWhomItWasGivenAfterTheirParentIsGone(t *testing.T) {
	grown := planted(t, childInASessionOfItsOwn)
	found, err := family.Members(grown.leader)
	require.NoError(t, err)
	require.NoError(t, grown.leader.Signal(syscall.SIGKILL))
	require.Error(t, grown.cmd.Wait())

	kept, err := family.Members(grown.leader, found...)

	require.NoError(t, err)
	assert.Contains(t, pidsOf(kept), grown.child)
	assert.NotContains(t, members(t, grown.leader), grown.child, "by itself it is no longer found")
}

func TestFamily_DropsWhomItWasGivenOnceTheNumberIsAnotherProcess(t *testing.T) {
	grown := planted(t, leavesItsChild)
	require.NoError(t, grown.cmd.Wait())
	stale := identity.Process{Group: grown.child, Start: "1", Boot: grown.leader.Boot}
	gone := grown.leader
	gone.Start = "999999999999999999"

	found, err := family.Members(gone, stale)

	require.NoError(t, err)
	assert.Empty(t, found)
}
