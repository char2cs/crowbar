package document

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/app/access/document/internal/port"
	"github.com/char2cs/crowbar/api/internal/app/model/documentview"
	"github.com/char2cs/crowbar/api/internal/app/model/fileview"
	folderplace "github.com/char2cs/crowbar/api/internal/domain/folder/place"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/file"
)

const (
	ruleOnFileWrite = "file-write"
	effectDeny      = "deny"
)

func New(
	folders port.Folders,
	constraints port.Constraints,
	contents port.Contents,
	host port.HostContents,
	spaces port.Spaces,
	stateRoot string,
) (
	access Access,
) {
	return &service{
		folders:     folders,
		constraints: constraints,
		contents:    contents,
		host:        host,
		spaces:      spaces,
		stateRoot:   stateRoot,
	}
}

type service struct {
	folders     port.Folders
	constraints port.Constraints
	contents    port.Contents
	host        port.HostContents
	spaces      port.Spaces
	stateRoot   string
}

func (s *service) Read(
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
	ref.Version = content.Version
	return documentview.Document{Ref: ref, Content: content.Content, Encoding: content.Encoding}, nil
}

func (s *service) Write(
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
	version, err := s.write(ctx, ref, text, encoding, target.Version)
	if err != nil {
		return documentview.Ref{}, fmt.Errorf("document access: write: %w", err)
	}
	ref.Version = version
	return ref, nil
}

func (s *service) Host(
	path string,
	transport documentview.Transport,
) (
	ref documentview.Ref,
	err error,
) {
	if transport != documentview.TransportLocal {
		return documentview.Ref{}, fmt.Errorf("document access: host: %w", ErrHostNeedsLocalTransport)
	}
	ref, err = s.resolveHost(path, transport)
	if err != nil {
		return documentview.Ref{}, err
	}
	if ref.Path != path {
		return documentview.Ref{}, fmt.Errorf("document access: host %q: not a canonical host path: %w", path, problem.ErrInvalidArgument)
	}
	return ref, nil
}

func (s *service) resolve(
	target documentview.Ref,
	transport documentview.Transport,
) (
	ref documentview.Ref,
	err error,
) {
	if target.ThreadID != "" && target.SpaceID != "" {
		return documentview.Ref{}, fmt.Errorf("document access: %q: both a thread and a space: %w", target.Path, problem.ErrInvalidArgument)
	}
	if target.ThreadID != "" || target.SpaceID != "" {
		ref = documentview.Ref{
			Authority: documentview.AuthorityWorkspace,
			ThreadID:  target.ThreadID,
			SpaceID:   target.SpaceID,
			Path:      target.Path,
		}
		return ref, nil
	}
	return s.resolveHost(target.Path, transport)
}

func (s *service) resolveHost(
	path string,
	transport documentview.Transport,
) (
	ref documentview.Ref,
	err error,
) {
	if !filepath.IsAbs(path) {
		return documentview.Ref{}, fmt.Errorf("document access: %q: no thread and not absolute: %w", path, problem.ErrInvalidArgument)
	}
	canon := workbench.Canonical(path)
	if s.isDaemonState(canon) {
		return documentview.Ref{}, fmt.Errorf("document access: %s: %w", canon, ErrDaemonState)
	}
	if transport != documentview.TransportLocal {
		return documentview.Ref{}, fmt.Errorf("document access: %s: %w", canon, ErrHostNeedsLocalTransport)
	}
	return documentview.Ref{Authority: documentview.AuthorityHost, Path: canon}, nil
}

func (s *service) isDaemonState(
	canon string,
) bool {
	hits, _ := workbench.Locate(canon, []string{s.stateRoot})
	return len(hits) > 0
}

func (s *service) spaceRoot(
	ctx context.Context,
	ref documentview.Ref,
) (
	root string,
	err error,
) {
	found, err := s.spaces.Get(ctx, ref.SpaceID)
	if err != nil {
		return "", fmt.Errorf("space %s: %w", ref.SpaceID, err)
	}
	canon := workbench.Canonical(filepath.Join(found.Root, ref.Path))
	if s.isDaemonState(canon) {
		return "", fmt.Errorf("%s: %w", canon, ErrDaemonState)
	}
	return found.Root, nil
}

func (s *service) read(
	ctx context.Context,
	ref documentview.Ref,
) (
	content workbench.Content,
	err error,
) {
	if ref.Authority == documentview.AuthorityHost {
		return s.host.ReadHostContent(ref.Path)
	}
	if ref.SpaceID != "" {
		return s.readSpace(ctx, ref)
	}
	place, err := s.folders.Place(ctx, ref.ThreadID)
	if err != nil {
		return workbench.Content{}, fmt.Errorf("place of %s: %w", ref.ThreadID, err)
	}
	return s.contents.ReadContent(place.Root, ref.Path)
}

func (s *service) write(
	ctx context.Context,
	ref documentview.Ref,
	text string,
	encoding string,
	base string,
) (
	version string,
	err error,
) {
	if ref.Authority == documentview.AuthorityHost {
		return s.host.WriteHostContent(ref.Path, text, encoding, base)
	}
	if ref.SpaceID != "" {
		return s.writeSpace(ctx, ref, text, encoding, base)
	}
	place, err := s.folders.Place(ctx, ref.ThreadID)
	if err != nil {
		return "", fmt.Errorf("place of %s: %w", ref.ThreadID, err)
	}
	if err := s.checkWritable(ctx, place); err != nil {
		return "", err
	}
	return s.contents.WriteContent(place.Root, ref.Path, text, encoding, base)
}

func (s *service) readSpace(
	ctx context.Context,
	ref documentview.Ref,
) (
	content workbench.Content,
	err error,
) {
	root, err := s.spaceRoot(ctx, ref)
	if err != nil {
		return workbench.Content{}, err
	}
	return s.contents.ReadContent(root, ref.Path)
}

func (s *service) writeSpace(
	ctx context.Context,
	ref documentview.Ref,
	text string,
	encoding string,
	base string,
) (
	version string,
	err error,
) {
	root, err := s.spaceRoot(ctx, ref)
	if err != nil {
		return "", err
	}
	return s.contents.WriteContent(root, ref.Path, text, encoding, base)
}

func (s *service) checkWritable(
	ctx context.Context,
	place folderplace.Document,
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

func (s *service) Admit(
	ctx context.Context,
	path string,
) error {
	_, err := s.Host(path, documentview.TransportOf(ctx))
	return err
}
