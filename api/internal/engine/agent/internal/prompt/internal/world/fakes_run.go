package world

import (
	"context"

	modelsession "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/launch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
)

type Spawner struct {
	Live    *table.Table[struct{}]
	API     *API
	ViaAPI  bool
	Inputs  []launch.SpawnInput
	Err     error
	Session string
}

func (s *Spawner) Spawn(
	_ context.Context,
	ThreadID string,
	providerID string,
	in launch.SpawnInput,
) (
	string,
	error,
) {
	s.Inputs = append(s.Inputs, in)
	if s.Err != nil {
		return "", s.Err
	}
	if s.ViaAPI {
		s.API.mu.Lock()
		s.API.Links[in.RunnerID] = true
		s.API.mu.Unlock()
	}
	err := s.Live.Add(modelsession.Runner{
		ID: in.RunnerID, ProviderID: providerID, CurrentChatID: ThreadID, TerminalSession: s.Session,
	})
	return in.RunnerID, err
}

type Displacer struct {
	Live    *table.Table[struct{}]
	Keep    bool
	Marked  []string
	Quitted []string
}

func (d *Displacer) MarkDisplaced(
	ThreadID string,
) {
	d.Marked = append(d.Marked, ThreadID)
}

func (d *Displacer) QuitOutgoing(
	_ context.Context,
	ThreadID string,
) error {
	d.Quitted = append(d.Quitted, ThreadID)
	if runner, ok := d.Live.ByThread(ThreadID); ok && !d.Keep {
		d.Live.Remove(runner.ID)
	}
	return nil
}

type Losses struct{ Lost []string }

func (l *Losses) LoseAPISession(
	_ context.Context,
	ThreadID string,
	_ modelsession.Runner,
	sessionID string,
	_ error,
) {
	l.Lost = append(l.Lost, ThreadID+"/"+sessionID)
}

type Interrupts struct{ OK bool }

func (i Interrupts) Interrupt(
	context.Context,
	modelsession.Runner,
) bool {
	return i.OK
}

type Endings struct {
	Marked []string
	Ended  []string
}

func (e *Endings) MarkEnding(
	_ modelsession.Runner,
	cause string,
) bool {
	e.Marked = append(e.Marked, cause)
	return true
}

func (e *Endings) EndMarked(
	_ context.Context,
	runner modelsession.Runner,
) error {
	e.Ended = append(e.Ended, runner.ID)
	return nil
}
