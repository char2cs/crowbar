package directory

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type FolderOwner struct {
	ID      extension.ID
	Name    string
	Enabled bool
	Remove  string
}

func (d *declarationBook) FolderOwners() (
	owners []FolderOwner,
) {
	for _, id := range d.Installed() {
		held, _ := d.Lookup(id)
		folders := held.Offer.Entry.Contributions.Folders
		if !folders.Owner {
			continue
		}
		owners = append(owners, FolderOwner{
			ID:      id,
			Name:    held.Offer.Entry.Name,
			Enabled: held.Available,
			Remove:  folders.Remove,
		})
	}
	return owners
}
