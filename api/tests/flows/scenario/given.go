package scenario

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/arrange"
)

var (
	ErrDuplicateName = errors.New("scenario: name declared twice in given")
	ErrSecondEngine  = errors.New("scenario: given declares more than one engine")
	ErrUnnamedRepo   = errors.New("scenario: with several repos each needs a name")
)

func (s Scenario) validateGiven() error {
	for _, fixture := range s.Given {
		if err := fixture.Validate(); err != nil {
			return err
		}
	}
	if err := s.validateNames(); err != nil {
		return err
	}
	return s.validateCounts()
}

func (s Scenario) validateNames() error {
	taken := map[string]struct{}{}
	for _, fixture := range s.Given {
		if err := claimNames(taken, fixture.ReferenceNames()); err != nil {
			return err
		}
	}
	return nil
}

func claimNames(
	taken map[string]struct{},
	names []string,
) error {
	for _, name := range names {
		if _, twice := taken[name]; twice {
			return fmt.Errorf("validate given: %q: %w", name, ErrDuplicateName)
		}
		taken[name] = struct{}{}
	}
	return nil
}

func (s Scenario) validateCounts() error {
	var engines, repos, unnamed int
	for _, fixture := range s.Given {
		if fixture.Engine != nil {
			engines++
		}
		if fixture.Repo != nil {
			repos++
			unnamed += unnamedCount(fixture.Repo)
		}
	}
	if engines > 1 {
		return ErrSecondEngine
	}
	if repos > 1 && unnamed > 0 {
		return ErrUnnamedRepo
	}
	return nil
}

func unnamedCount(
	repo *arrange.RepoFixture,
) int {
	if repo.Name == "" {
		return 1
	}
	return 0
}

func (s Scenario) hostNames() (names map[string]struct{}) {
	names = map[string]struct{}{}
	for _, fixture := range s.Given {
		for _, host := range fixture.Hosts {
			names[host.Name] = struct{}{}
		}
	}
	return names
}
