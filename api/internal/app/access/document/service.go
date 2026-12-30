package document

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"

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
	folders interface {
		port.Folders
		port.Rows
	},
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
		rows:        folders,
		constraints: constraints,
		contents:    contents,
		host:        host,
		spaces:      spaces,
		stateRoot:   stateRoot,
	}
}

type service struct {
	folders     port.Folders
	rows        port.Rows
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
	doc = documentview.Document{Ref: ref, Content: content.Content, Encoding: content.Encoding, Version: content.Version}
	return doc, nil
}

func (s *service) Write(
	ctx context.Context,
	target documentview.Ref,
	change documentview.Change,
	transport documentview.Transport,
) (
	written documentview.Revision,
	err error,
) {
	ref, err := s.resolve(target, transport)
	if err != nil {
		return documentview.Revision{}, err
	}
	version, err := s.write(ctx, ref, workbench.Replacement(change))
	if err != nil {
		return documentview.Revision{}, fmt.Errorf("document access: write: %w", err)
	}
	return documentview.Revision{Ref: ref, Version: version}, nil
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
	named := len(slices.DeleteFunc(
		[]string{target.ThreadID, target.SpaceID, target.FolderID},
		func(id string) bool { return id == "" },
	))
	if named > 1 {
		return documentview.Ref{}, fmt.Errorf("document access: %q: more than one of thread, space and row: %w",
			target.Path, problem.ErrInvalidArgument)
	}
	if named == 1 {
		ref = documentview.Ref{
			Authority: documentview.AuthorityWorkspace,
			ThreadID:  target.ThreadID,
			SpaceID:   target.SpaceID,
			FolderID:  target.FolderID,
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
	return found.Root, s.outsideDaemonState(found.Root, ref.Path)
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
	place, err := s.placeOf(ctx, ref)
	if err != nil {
		return workbench.Content{}, err
	}
	return s.contents.ReadContent(place.Root, ref.Path)
}

func (s *service) write(
	ctx context.Context,
	ref documentview.Ref,
	change workbench.Replacement,
) (
	version string,
	err error,
) {
	if ref.Authority == documentview.AuthorityHost {
		return s.host.WriteHostContent(ctx, ref.Path, change)
	}
	if ref.SpaceID != "" {
		return s.writeSpace(ctx, ref, change)
	}
	place, err := s.placeOf(ctx, ref)
	if err != nil {
		return "", err
	}
	if err := s.checkWritable(ctx, place); err != nil {
		return "", err
	}
	return s.contents.WriteContent(ctx, place.Root, ref.Path, change)
}

func (s *service) placeOf(
	ctx context.Context,
	ref documentview.Ref,
) (
	place folderplace.Document,
	err error,
) {
	if ref.FolderID != "" {
		return s.rowPlace(ctx, ref)
	}
	place, err = s.folders.Place(ctx, ref.ThreadID)
	if err != nil {
		return folderplace.Document{}, fmt.Errorf("place of %s: %w", ref.ThreadID, err)
	}
	return place, nil
}

func (s *service) rowPlace(
	ctx context.Context,
	ref documentview.Ref,
) (
	place folderplace.Document,
	err error,
) {
	place, err = s.rows.RowPlace(ctx, ref.FolderID)
	if err != nil {
		return folderplace.Document{}, fmt.Errorf("place of row %s: %w", ref.FolderID, err)
	}
	return place, s.outsideDaemonState(place.Root, ref.Path)
}

func (s *service) outsideDaemonState(
	root string,
	path string,
) error {
	canon := workbench.Canonical(filepath.Join(root, path))
	if s.isDaemonState(canon) {
		return fmt.Errorf("%s: %w", canon, ErrDaemonState)
	}
	return nil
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
	change workbench.Replacement,
) (
	version string,
	err error,
) {
	root, err := s.spaceRoot(ctx, ref)
	if err != nil {
		return "", err
	}
	return s.contents.WriteContent(ctx, root, ref.Path, change)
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
