package registry

import (
	"errors"
	"fmt"
	"slices"
)

var ErrUnknownDestination = errors.New("registry: unknown destination")

type Destination string

const (
	DestinationEngine  Destination = "Engine"
	DestinationGit     Destination = "git ext"
	DestinationShell   Destination = "shell"
	DestinationCut     Destination = "cut"
	DestinationDead    Destination = "dead"
	DestinationRetired Destination = "retired"
)

func liveDestinations() []Destination {
	return []Destination{DestinationEngine, DestinationGit, DestinationShell}
}

func retiredDestinations() []Destination {
	return []Destination{DestinationCut, DestinationDead, DestinationRetired}
}

func (d Destination) IsRetired() bool {
	return slices.Contains(retiredDestinations(), d)
}

func (d Destination) Validate() error {
	known := slices.Contains(liveDestinations(), d) || d.IsRetired()
	if !known {
		return fmt.Errorf("validate destination: %q: %w", string(d), ErrUnknownDestination)
	}
	return nil
}
