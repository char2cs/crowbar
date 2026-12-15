package app_test

import (
	"maps"
	"os"
	"slices"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/extensions/git/internal/app"
)

const (
	manifestPath        = "../../crowbar.extension.yaml"
	timerPrefix         = "timer:"
	newThreadOpens      = "new-thread"
	unroutedReviewScope = "git.review-scope"
)

type manifestAction struct {
	ID    string         `yaml:"id"`
	Opens map[string]any `yaml:"opens"`
}

type manifestTool struct {
	Name string `yaml:"name"`
}

type manifestTimer struct {
	ID string `yaml:"id"`
}

type manifest struct {
	Contributes struct {
		Actions  []manifestAction `yaml:"actions"`
		Handlers []string         `yaml:"handlers"`
		Slots    []string         `yaml:"slots"`
		Tools    []manifestTool   `yaml:"tools"`
	} `yaml:"contributes"`
	Events struct {
		Subscribe []string `yaml:"subscribe"`
	} `yaml:"events"`
	Schedule []manifestTimer `yaml:"schedule"`
}

func loadManifest(t *testing.T) manifest {
	t.Helper()
	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatalf("read manifest: %v", err)
	}
	var declared manifest
	if err = yaml.Unmarshal(raw, &declared); err != nil {
		t.Fatalf("parse manifest: %v", err)
	}
	return declared
}

func (m manifest) callableActions() (ids []string) {
	ids = slices.Clone(m.Contributes.Handlers)
	for _, action := range m.Contributes.Actions {
		if _, coreOpens := action.Opens[newThreadOpens]; !coreOpens {
			ids = append(ids, action.ID)
		}
	}
	return ids
}

func (m manifest) subscribedEvents() (events []string) {
	events = append(slices.Clone(m.Events.Subscribe), "extension.activated", "permission.granted")
	for _, timer := range m.Schedule {
		events = append(events, timerPrefix+timer.ID)
	}
	return events
}

func (m manifest) toolNames() (names []string) {
	names = make([]string, 0, len(m.Contributes.Tools))
	for _, tool := range m.Contributes.Tools {
		names = append(names, tool.Name)
	}
	return names
}

func routedIDs[V any](routes map[string]V) []string {
	return slices.Sorted(maps.Keys(routes))
}

func missingFrom(
	wanted []string,
	routed []string,
) (missing []string) {
	for _, id := range wanted {
		if !slices.Contains(routed, id) {
			missing = append(missing, id)
		}
	}
	return missing
}

type coverageCase struct {
	name    string
	wanted  []string
	routed  []string
	allowed []string
}

func (tc coverageCase) run(t *testing.T) {
	missing := missingFrom(tc.wanted, tc.routed)
	if !slices.Equal(missing, tc.allowed) {
		t.Fatalf("manifest ids without a handler = %v, allowed %v", missing, tc.allowed)
	}
	if undeclared := missingFrom(tc.routed, tc.wanted); len(undeclared) != 0 {
		t.Fatalf("handlers the manifest does not declare: %v", undeclared)
	}
}

func TestBuildRoutesEveryManifestEntryAndNothingElse(t *testing.T) {
	declared := loadManifest(t)
	routes, err := app.Build(app.Imports{})
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	cases := []coverageCase{
		{"actions", declared.callableActions(), routedIDs(routes.Actions), []string{unroutedReviewScope}},
		{"tools", declared.toolNames(), routedIDs(routes.Tools), nil},
		{"events", declared.subscribedEvents(), routedIDs(routes.Events), nil},
		{"slots", declared.Contributes.Slots, routedIDs(routes.Slots), nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
	_, found := routes.Migrations[0]
	if !found || len(routes.Migrations) != 1 {
		t.Fatalf("migrations = %v, want exactly migration 0", slices.Collect(maps.Keys(routes.Migrations)))
	}
	if len(routes.Serves) != 0 {
		t.Fatalf("serves = %v, want none", slices.Collect(maps.Keys(routes.Serves)))
	}
}
