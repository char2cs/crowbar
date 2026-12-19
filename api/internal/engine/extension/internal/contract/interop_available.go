package contract

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

func (i *Interop) Available(
	consumer extension.ID,
	iface string,
) (
	available bool,
) {
	ref, listed := i.usedRef(consumer, iface)
	if !listed {
		return false
	}
	_, err := i.directory.Route(ref)
	return err == nil
}
