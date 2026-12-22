package document

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/app/model/documentview"
	"github.com/char2cs/crowbar/api/internal/app/model/fileview"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/file"
)

func New(
	folders Folders,
	constraints Constraints,
	contents Contents,
	host HostContents,
	stateRoot string,
) (
	access *Service,
) {
	return &Service{
		folders:     folders,
		constraints: constraints,
		contents:    contents,
		host:        host,
		stateRoot:   stateRoot,
	}
}

type Service struct {
	folders     Folders
	constraints Constraints
	contents    Contents
	host        HostContents
	stateRoot   string
}

func (s *Service) Read(
	ctx context.Context,
	target documentview.Ref,
	transport documentview.Transport,
) (
	doc documentview.Document,
	err error,
) {
	ref, err := s.resolve(target, transport)
	if err != nil {
		return documentview.Document{}, err
	}
	content, err := s.read(ctx, ref)
	if err != nil {
		return documentview.Document{}, fmt.Errorf("document access: read: %w", err)
	}
	return documentview.Document{Ref: ref, Content: content.Content, Encoding: content.Encoding}, nil
}

func (s *Service) Write(
	ctx context.Context,
	target documentview.Ref,
	text string,
	encoding string,
	transport documentview.Transport,
) (
	ref documentview.Ref,
	err error,
) {
	ref, err = s.resolve(target, transport)
	if err != nil {
		return documentview.Ref{}, err
	}
	if err := s.write(ctx, ref, text, encoding); err != nil {
		return documentview.Ref{}, fmt.Errorf("document access: write: %w", err)
	}
	return ref, nil
}

func (s *Service) Host(
	path string,
	transport documentview.Transport,
) (
	ref documentview.Ref,
	err error,
) {
	if transport != documentview.TransportLocal {
		return documentview.Ref{}, fmt.Errorf("document access: host: %w", ErrHostNeedsLocalTransport)
	}
	ref, err = s.resolve(documentview.Ref{Path: path}, transport)
	if err != nil {
		return documentview.Ref{}, err
	}
	if ref.Path != path {
		return documentview.Ref{}, fmt.Errorf("document access: host %q: not a canonical host path: %w", path, problem.ErrInvalidArgument)
	}
	return ref, nil
}

func (s *Service) resolve(
	target documentview.Ref,
	transport documentview.Transport,
) (
	ref documentview.Ref,
	err error,
) {
	if target.ThreadID != "" {
		return documentview.Ref{Authority: documentview.AuthorityWorkspace, ThreadID: target.ThreadID, Path: target.Path}, nil
	}
	if !filepath.IsAbs(target.Path) {
		return documentview.Ref{}, fmt.Errorf("document access: %q: no thread and not absolute: %w", target.Path, problem.ErrInvalidArgument)
	}
	canon := workbench.Canonical(target.Path)
	if hits, _ := workbench.Locate(canon, []string{s.stateRoot}); len(hits) > 0 {
		return documentview.Ref{}, fmt.Errorf("document access: %s: %w", canon, ErrDaemonState)
	}
	if transport != documentview.TransportLocal {
		return documentview.Ref{}, fmt.Errorf("document access: %s: %w", canon, ErrHostNeedsLocalTransport)
	}
	return documentview.Ref{Authority: documentview.AuthorityHost, Path: canon}, nil
}

func (s *Service) read(
	ctx context.Context,
	ref documentview.Ref,
) (
	content workbench.Content,
	err error,
) {
	if ref.Authority == documentview.AuthorityHost {
		return s.host.ReadHostContent(ref.Path)
	}
	place, err := s.folders.Place(ctx, ref.ThreadID)
	if err != nil {
		return workbench.Content{}, fmt.Errorf("place of %s: %w", ref.ThreadID, err)
	}
	return s.contents.ReadContent(place.Root, ref.Path)
}

func (s *Service) write(
	ctx context.Context,
	ref documentview.Ref,
	text string,
	encoding string,
) error {
	if ref.Authority == documentview.AuthorityHost {
		return s.host.WriteHostContent(ref.Path, text, encoding)
	}
	place, err := s.folders.Place(ctx, ref.ThreadID)
	if err != nil {
		return fmt.Errorf("place of %s: %w", ref.ThreadID, err)
	}
	if err := s.checkWritable(ctx, place); err != nil {
		return err
	}
	return s.contents.WriteContent(place.Root, ref.Path, text, encoding)
}

func (s *Service) checkWritable(
	ctx context.Context,
	place Place,
) error {
	if place.Owner == "" {
		return nil
	}
	rules, err := s.constraints.Constraints(ctx, place.Owner, place.FolderKey)
	if err != nil {
		return fmt.Errorf("constraints of %s: %w", place.Owner, err)
	}
	for _, rule := range rules {
		if rule.On == ruleOnFileWrite && rule.Effect == effectDeny {
			return fileview.Refused{Extension: place.Owner, Reason: rule.Reason}
		}
	}
	return nil
}
