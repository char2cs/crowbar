package scopetest

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
)

func Descend(
	path []domain.ExtensionID,
) (
	chain scope.Chain,
	err error,
) {
	for _, extension := range path {
		chain, err = chain.Descend(extension)
		if err != nil {
			return chain, err
		}
	}
	return chain, nil
}
