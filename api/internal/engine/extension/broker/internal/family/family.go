package family

import (
	"cmp"
	"errors"
	"slices"
	"syscall"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/identity"
)

const nobody = -1

func Members(
	leader identity.Process,
	known ...identity.Process,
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
		leader.Group = nobody
	}
	for _, each := range related(rows, leader, known) {
		members = append(members, identity.Process{Group: each.pid, Start: each.start, Boot: boot})
	}
	return members, nil
}

func reused(
	rows []row,
	leader identity.Process,
) bool {
	return slices.ContainsFunc(rows, func(
		each row,
	) bool {
		live := each.pid == leader.Group && !each.zombie
		return live && each.start != leader.Start
	})
}

func related(
	rows []row,
	leader identity.Process,
	known []identity.Process,
) (
	found []row,
) {
	chosen := recognised(rows, known)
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

func recognised(
	rows []row,
	known []identity.Process,
) (
	chosen map[int]struct{},
) {
	chosen = map[int]struct{}{}
	for _, each := range rows {
		same := func(one identity.Process) bool { return one.Group == each.pid && one.Start == each.start }
		if slices.ContainsFunc(known, same) {
			chosen[each.pid] = struct{}{}
		}
	}
	return chosen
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
	inSession := each.session == leader.Group || has(chosen, each.session)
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
