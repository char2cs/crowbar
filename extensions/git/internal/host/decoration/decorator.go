package decoration

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate"
	domaintarget "github.com/char2cs/crowbar/extensions/git/internal/decorate/target"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/view"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/option"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/surface"
)

type decorator struct {
	store surface.Client
}

func (d decorator) Set(
	target domaintarget.Target,
	name string,
	items []view.Decoration,
) error {
	encoded, err := option.EncodeTarget(string(target.Kind), target.ID, target.Path)
	if err != nil {
		return err
	}
	err = d.store.Set(encoded, name, encodeDecorations(items))
	var failure problem.Error
	if errors.As(err, &failure) && failure.Kind == problem.KindFull {
		return decorate.FullError{Target: target}
	}
	return err
}

func (d decorator) Clear(
	target domaintarget.Target,
	name string,
) error {
	encoded, err := option.EncodeTarget(string(target.Kind), target.ID, target.Path)
	if err != nil {
		return err
	}
	return d.store.Clear(encoded, name)
}
