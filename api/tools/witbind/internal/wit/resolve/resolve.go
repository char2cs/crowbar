package resolve

import (
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/contract"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

func Resolve(loaded *contract.Contract) error {
	resolver := &witResolver{
		contract: loaded,
		scopes:   make(map[*model.Interface]map[string]*model.Type),
		active:   make(map[*model.Interface]bool),
	}
	for _, iface := range loaded.Interfaces {
		if _, err := resolver.scope(iface); err != nil {
			return err
		}
	}
	for _, pkg := range loaded.Packages {
		if err := resolver.resolveWorlds(pkg); err != nil {
			return err
		}
	}
	return nil
}
