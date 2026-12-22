package search

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/access/search/internal/matcher"
	"github.com/char2cs/crowbar/api/internal/app/access/search/internal/port"
	"github.com/char2cs/crowbar/api/internal/app/model/fileview"
	"github.com/char2cs/crowbar/api/internal/app/model/searchview"
	folderplace "github.com/char2cs/crowbar/api/internal/domain/folder/place"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/search"
)

const (
	ruleOnFileWrite = "file-write"
	effectDeny      = "deny"
)

func New(
	folders port.Folders,
	constraints port.Constraints,
	matchers matcher.Matchers,
	engine port.Engine,
) (
	access Access,
) {
	return &service{folders: folders, constraints: constraints, matchers: matchers, engine: engine}
}

type service struct {
	folders     port.Folders
	constraints port.Constraints
	matchers    matcher.Matchers
	engine      port.Engine
}

func (s *service) Search(
	ctx context.Context,
	threadID string,
	req searchview.RequestView,
) (
	result searchview.ResultView,
	err error,
) {
	place, skip, err := s.scope(ctx, threadID)
	if err != nil {
		return searchview.ResultView{}, err
	}
	resp, err := s.engine.Search(ctx, place.Root, searchRequest(req), skip)
	if err != nil {
		return searchview.ResultView{}, err
	}
	return resultView(resp), nil
}

func (s *service) Replace(
	ctx context.Context,
	threadID string,
	req searchview.ReplaceRequestView,
) error {
	place, skip, err := s.scope(ctx, threadID)
	if err != nil {
		return err
	}
	if err := s.checkWritable(ctx, place); err != nil {
		return err
	}
	return s.engine.Replace(ctx, place.Root, replaceRequest(req), skip)
}

func (s *service) scope(
	ctx context.Context,
	threadID string,
) (
	place folderplace.Place,
	skip workbench.Skipper,
	err error,
) {
	place, err = s.folders.Place(ctx, threadID)
	if err != nil {
		return folderplace.Place{}, nil, fmt.Errorf("search access: place of thread %s: %w", threadID, err)
	}
	sources, err := s.folders.IgnoreSources(ctx, place.Space)
	if err != nil {
		return folderplace.Place{}, nil, fmt.Errorf("search access: ignore patterns of space %s: %w", place.Space, err)
	}
	return place, matcher.New(s.matchers, place.Root, sources), nil
}

func (s *service) checkWritable(
	ctx context.Context,
	place folderplace.Place,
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
			return fileview.Refused{Extension: place.Owner, Reason: rule.Reason}
		}
	}
	return nil
}

func searchRequest(
	req searchview.RequestView,
) (
	out workbench.Request,
) {
	return workbench.Request{
		Query:         req.Query,
		CaseSensitive: req.CaseSensitive,
		WholeWord:     req.WholeWord,
		Regex:         req.Regex,
		Include:       req.Include,
		Exclude:       req.Exclude,
	}
}

func replaceRequest(
	req searchview.ReplaceRequestView,
) (
	out workbench.ReplaceRequest,
) {
	return workbench.ReplaceRequest{
		Query:         req.Query,
		Replacement:   req.Replacement,
		Scope:         req.Scope,
		CaseSensitive: req.CaseSensitive,
		WholeWord:     req.WholeWord,
		Regex:         req.Regex,
	}
}

func resultView(
	resp workbench.Response,
) (
	view searchview.ResultView,
) {
	view = searchview.ResultView{Results: []searchview.HitView{}, Truncated: resp.Truncated}
	for _, hit := range resp.Results {
		view.Results = append(view.Results, searchview.HitView{
			FilePath:   hit.FilePath,
			LineNumber: hit.LineNumber,
			LineText:   hit.LineText,
			MatchStart: hit.MatchStart,
			MatchEnd:   hit.MatchEnd,
		})
	}
	return view
}
