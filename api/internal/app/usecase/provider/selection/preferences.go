package selection

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func checkPreferences(
	prefs []domain.AgentProviderPreference,
) error {
	seen := make(map[string]struct{}, len(prefs))
	for _, pref := range prefs {
		if pref.ProviderID == "" {
			return problem.New(problem.InvalidArgument, "provider id is required")
		}
		if _, dup := seen[pref.ProviderID]; dup {
			return problem.New(problem.InvalidArgument, fmt.Sprintf("provider %s listed twice", pref.ProviderID))
		}
		seen[pref.ProviderID] = struct{}{}
	}
	return nil
}
