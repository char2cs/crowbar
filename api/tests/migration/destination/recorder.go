package destination

import (
	"context"
	"errors"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/folder/intake"
	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"

	"github.com/char2cs/crowbar/api/internal/domain/operation"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

const (
	HandoffPrefix = "handoff:"
	HandoffLocks  = "locks/"
	HandoffMoves  = "move/"
)

type Recorder struct {
	Puts   map[string]int
	Values map[string][]byte
	Seen   int
	KillAt int
}

var ErrKilled = errors.New("killed at a durable write")

func NewRecorder() *Recorder {
	return &Recorder{Puts: map[string]int{}, Values: map[string][]byte{}}
}

func (r *Recorder) put(
	key string,
) error {
	r.Seen++
	if r.Seen == r.KillAt {
		return ErrKilled
	}
	r.Puts[key]++
	return nil
}

func (r *Recorder) Keys(
	prefix string,
) (
	found []string,
) {
	for key := range r.Puts {
		if strings.HasPrefix(key, prefix) {
			found = append(found, key)
		}
	}
	return found
}

func (r *Recorder) Put(
	_ context.Context,
	key string,
	value []byte,
) error {
	r.Values[key] = value
	return r.put(HandoffPrefix + key)
}

func (r *Recorder) Move(
	_ context.Context,
	thread domainthread.ID,
	_ string,
) error {
	return r.put("move:" + thread.String())
}

func (r *Recorder) PutFolder(
	_ context.Context,
	write intake.Write,
) error {
	return r.put("folder:" + write.Folder.ID)
}

func (r *Recorder) MintThread(
	_ context.Context,
	thread intake.Minted,
) error {
	return r.put("minted:" + thread.ID.String())
}

func (r *Recorder) PutThread(
	_ context.Context,
	write intake.ThreadWrite,
) error {
	return r.put("thread:" + write.Record.ID.String())
}

func (r *Recorder) PutOperation(
	_ context.Context,
	op operation.Operation,
) error {
	return r.put("operation:" + string(op.State) + ":" + op.ID)
}

func (r *Recorder) DropLegacy(
	context.Context,
) error {
	return r.put("drop-legacy")
}

func (r *Recorder) PutSession(
	context.Context,
	domainterminal.Record,
) error {
	return nil
}

func (r *Recorder) Close() error {
	return nil
}
