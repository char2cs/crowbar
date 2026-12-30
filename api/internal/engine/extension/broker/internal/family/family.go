package family

import (
	"cmp"
	"errors"
	"slices"
	"syscall"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/identity"
)

func Members(
	leader identity.Process,
) (
	members []identity.Process,
	err error,
) {
	boot, err := identity.BootID()
	if err != nil {
		return nil, err
	}
	if leader.Boot != boot {
		return nil, nil
	}
	rows, err := table()
	if err != nil {
		return nil, err
	}
	if reused(rows, leader) {
		return nil, nil
	}
	for _, each := range related(rows, leader) {
		members = append(members, identity.Process{Group: each.pid, Start: each.start, Boot: boot})
	}
	return members, nil
}

func reused(
	rows []row,
	leader identity.Process,
) bool {
	return slices.ContainsFunc(rows, func(each row) bool {
		live := each.pid == leader.Group && !each.zombie
		return live && leader.Start != "" && each.start != leader.Start
	})
}

func related(
	rows []row,
	leader identity.Process,
) (
	found []row,
) {
	chosen := map[int]struct{}{}
	for grown := true; grown; {
		grown = adopt(rows, leader, chosen)
	}
	for _, each := range rows {
		if has(chosen, each.pid) && !each.zombie {
			found = append(found, each)
		}
	}
	return parentsFirst(found, leader.Group)
}

func adopt(
	rows []row,
	leader identity.Process,
	chosen map[int]struct{},
) (
	grown bool,
) {
	for _, each := range rows {
		if has(chosen, each.pid) || !belongs(each, leader, chosen) {
			continue
		}
		chosen[each.pid] = struct{}{}
		grown = true
	}
	return grown
}

func belongs(
	each row,
	leader identity.Process,
	chosen map[int]struct{},
) bool {
	if !notBefore(each.start, leader.Start) {
		return false
	}
	isLeader := each.pid == leader.Group
	inSession := each.session == leader.Group
	return isLeader || inSession || has(chosen, each.parent)
}

func has(
	chosen map[int]struct{},
	pid int,
) bool {
	_, found := chosen[pid]
	return found
}

func notBefore(
	start string,
	since string,
) bool {
	order := cmp.Or(cmp.Compare(len(start), len(since)), cmp.Compare(start, since))
	return order >= 0
}

func Signal(
	members []identity.Process,
	signal syscall.Signal,
) (
	err error,
) {
	for _, member := range members {
		err = errors.Join(err, member.Signal(signal))
	}
	return err
}
