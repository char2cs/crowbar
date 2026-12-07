package search

import (
	"context"
	"fmt"

	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/search"
)

func New(
	folders Folders,
	constraints Constraints,
	matchers Matchers,
) (
	access Access,
) {
	return &service{folders: folders, constraints: constraints, matchers: matchers}
}

type service struct {
	folders     Folders
	constraints Constraints
	matchers    Matchers
}

func (s *service) Search(
	ctx context.Context,
	threadID string,
	req workbench.SearchRequest,
) (
	resp workbench.SearchResponse,
	err error,
) {
	place, skip, err := s.scope(ctx, threadID)
	if err != nil {
		return workbench.SearchResponse{}, err
	}
	return workbench.Search(ctx, place.Root, req, skip)
}

func (s *service) Replace(
	ctx context.Context,
	threadID string,
	req workbench.ReplaceRequest,
) error {
	place, skip, err := s.scope(ctx, threadID)
	if err != nil {
		return err
	}
	if err := s.checkWritable(ctx, place); err != nil {
		return err
	}
	return workbench.Replace(ctx, place.Root, req, skip)
}

func (s *service) scope(
	ctx context.Context,
	threadID string,
) (
	place Place,
	skip workbench.Skipper,
	err error,
) {
	place, err = s.folders.Place(ctx, threadID)
	if err != nil {
		return Place{}, nil, fmt.Errorf("search access: place of thread %s: %w", threadID, err)
	}
	sources, err := s.folders.IgnoreSources(ctx, place.Space)
	if err != nil {
		return Place{}, nil, fmt.Errorf("search access: ignore patterns of space %s: %w", place.Space, err)
	}
	return place, skipper{matcher: s.matchers.Build(relevant(place.Root, sources))}, nil
}

func (s *service) checkWritable(
	ctx context.Context,
	place Place,
) error {
	if place.Owner == "" {
		return nil
	}
	rules, err := s.constraints.Constraints(ctx, place.Owner, place.FolderKey)
	if err != nil {
		return fmt.Errorf("search access: constraints of %s: %w", place.Owner, err)
	}
	for _, rule := range rules {
		if rule.On == ruleOnFileWrite && rule.Effect == effectDeny {
			return Refused{Extension: place.Owner, Reason: rule.Reason}
		}
	}
	return nil
}
