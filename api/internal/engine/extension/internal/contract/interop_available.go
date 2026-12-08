package contract

import "github.com/char2cs/crowbar/api/internal/domain"

func (i *Interop) Available(
	consumer domain.ExtensionID,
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
