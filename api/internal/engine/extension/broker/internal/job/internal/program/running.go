package program

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/family"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/identity"
)

type running struct {
	spawner   *spawner
	cmd       *exec.Cmd
	pipes     pipes
	leader    identity.Process
	known     []identity.Process
	exited    chan struct{}
	drained   chan struct{}
	broke     chan error
	waited    error
	abandoned error
}

func (r *running) watch(
	streams Streams,
) (
	err error,
) {
	r.exited, r.drained = make(chan struct{}), make(chan struct{})
	r.broke = make(chan error, possibleSays)
	r.pipes.pump(streams, r.broke, r.drained)
	err = errors.Join(r.pipes.handOver(), r.record())
	go r.wait()
	return err
}

func (r *running) record() (err error) {
	leader, alive, err := identity.Capture(r.cmd.Process.Pid)
	if err != nil {
		return fmt.Errorf("job: identify: %w", err)
	}
	if !alive {
		return errors.New("job: the program could not be identified")
	}
	r.leader = leader
	if err = r.spawner.records.Add(leader.Group); err != nil {
		return fmt.Errorf("job: record: %w", err)
	}
	return nil
}

func (r *running) wait() {
	err := r.cmd.Wait()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		r.waited = fmt.Errorf("job: wait: %w", err)
	}
	close(r.exited)
}

func (r *running) follow(
	ctx context.Context,
) (
	exit Exit,
	err error,
) {
	broken := r.first(ctx)
	stopped := !closed(r.exited) && broken == nil
	ended := r.end()
	exit = r.exit()
	exit.Stopped = stopped
	return exit, errors.Join(broken, r.late(), r.waited, ended)
}

func (r *running) first(
	ctx context.Context,
) (
	broken error,
) {
	select {
	case <-r.exited:
		return nil
	case <-ctx.Done():
		return nil
	case broken = <-r.broke:
		return broken
	}
}

func (r *running) late() (err error) {
	select {
	case err = <-r.broke:
		return err
	default:
		return nil
	}
}

func (r *running) exit() (exit Exit) {
	state := r.cmd.ProcessState
	status, ok := state.Sys().(syscall.WaitStatus)
	if ok && status.Signaled() {
		return Exit{Code: noCode, Signal: status.Signal().String()}
	}
	return Exit{Code: state.ExitCode()}
}

func (r *running) end() (err error) {
	err = r.signal(syscall.SIGTERM)
	err = errors.Join(err, r.settle())
	for range roundsToCatchForks {
		err = errors.Join(err, r.signal(syscall.SIGKILL))
	}
	<-r.exited
	r.drain()
	return errors.Join(err, r.abandoned, r.spawner.records.Remove(r.leader.Group), r.pipes.close())
}

func (r *running) settle() (err error) {
	grace := r.spawner.timer.After(r.spawner.grace)
	stop := make(chan struct{})
	awaited := make(chan error, 1)
	gone := make(chan struct{})
	members := r.known
	go func() {
		awaited <- family.Await(members, stop)
		close(gone)
	}()
	waitAll(grace, gone, r.exited, r.drained)
	close(stop)
	return <-awaited
}

func (r *running) drain() {
	if closed(r.drained) {
		return
	}
	select {
	case <-r.drained:
	case <-r.spawner.timer.After(r.spawner.grace):
		r.abandoned = r.pipes.abandon()
		<-r.drained
	}
}

func (r *running) signal(
	signal syscall.Signal,
) (
	err error,
) {
	if err = r.look(); err != nil {
		err = errors.Join(err, r.direct(signal))
	}
	return errors.Join(err, family.Signal(r.known, signal))
}

func (r *running) look() (err error) {
	found, err := r.spawner.members(r.leader, r.known...)
	if err != nil {
		return fmt.Errorf("job: list the program's family: %w", err)
	}
	r.known = found
	return nil
}

func (r *running) direct(
	signal syscall.Signal,
) (
	err error,
) {
	err = r.cmd.Process.Signal(signal)
	if errors.Is(err, os.ErrProcessDone) {
		return nil
	}
	return err
}

func waitAll(
	until <-chan time.Time,
	events ...<-chan struct{},
) {
	for _, event := range events {
		select {
		case <-event:
		case <-until:
			return
		}
	}
}

func closed(
	channel <-chan struct{},
) bool {
	select {
	case <-channel:
		return true
	default:
		return false
	}
}
