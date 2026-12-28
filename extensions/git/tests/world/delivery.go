package world

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
)

type delivery struct {
	guest.Router
	host *fake.Host
}

func (d delivery) Action(
	id string,
	call invocation.Call,
	values string,
) (
	result answer.ActionResult,
	err error,
) {
	result, err = d.Router.Action(id, call, values)
	return result, d.after(err)
}

func (d delivery) Tool(
	name string,
	call invocation.Call,
	args string,
) (
	outcome answer.ToolOutcome,
	err error,
) {
	outcome, err = d.Router.Tool(name, call, args)
	return outcome, d.after(err)
}

func (d delivery) Event(
	call invocation.Call,
	event invocation.Event,
) error {
	return d.after(d.Router.Event(call, event))
}

func (d delivery) after(err error) error {
	for handed := d.host.Events.TakeSpread(); len(handed) > 0; handed = d.host.Events.TakeSpread() {
		for _, errand := range handed {
			err = errors.Join(err, d.deliver(errand.Name, errand.Space, errand.Folders))
		}
	}
	return errors.Join(err, checkDeclared(d.host.Events.Emitted()))
}

func (d delivery) deliver(
	name string,
	space string,
	folders []string,
) (err error) {
	for _, key := range folders {
		held, found := d.host.Folders.Find(space, key)
		if !found {
			continue
		}
		call := invocation.Call{SpaceID: space, FolderKey: key, FolderID: held.ID}
		err = errors.Join(err, d.Router.Event(call, invocation.Event{Name: name}))
	}
	return err
}
