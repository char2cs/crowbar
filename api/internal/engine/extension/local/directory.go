package local

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainbundle "github.com/char2cs/crowbar/api/internal/domain/extension/bundle"

	glebarez "github.com/glebarez/sqlite"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/incoming"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/serve"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	queueFailure   = "extension: queue: %w"
	requestFailure = "extension: request uninstall: %w"
	authorFailure  = "extension: author of %s: %w"
)

type directory struct {
	unpacker bundle.Unpacker
	incoming incoming.Incoming
	bundles  serve.Files
	database string
	carried  domainbundle.Bundle
}

func (l *directory) Queue(
	ctx context.Context,
	path string,
) (
	queued Queued,
	err error,
) {
	unpacked, err := l.unpacker.Inspect(ctx, path)
	if err != nil {
		return Queued{}, fmt.Errorf(queueFailure, err)
	}
	if _, err = l.unpacker.Receive(path); err != nil {
		return Queued{}, fmt.Errorf(queueFailure, err)
	}
	return Queued{ID: unpacked.ID, Version: unpacked.Version}, nil
}

func (l *directory) RequestUninstall(
	id string,
	version string,
	digest string,
) error {
	if err := l.incoming.Request(incoming.UninstallRequest{ID: id, Version: version, Digest: digest}); err != nil {
		return fmt.Errorf(requestFailure, err)
	}
	return nil
}

func (l *directory) Author(
	id extension.ID,
) (
	author string,
	err error,
) {
	author, err = l.bundles.Author(id)
	if err != nil {
		return "", fmt.Errorf(authorFailure, id, err)
	}
	return author, nil
}

const pendingFailure = "extension: incoming: %w"

func (l *directory) Pending(
	ctx context.Context,
) (
	entries []Entry,
	err error,
) {
	paths, err := l.incoming.Files()
	if err != nil {
		return nil, fmt.Errorf(pendingFailure, err)
	}
	for _, path := range paths {
		if err = ctx.Err(); err != nil {
			return nil, err
		}
		entries = append(entries, l.entryOf(ctx, path))
	}
	return entries, nil
}

func (l *directory) Discard(
	path string,
) error {
	return l.incoming.Discard(path)
}

func (l *directory) Quarantine(
	path string,
) error {
	return l.incoming.Quarantine(path)
}

func (l *directory) Folder() (
	dir string,
	err error,
) {
	dir, err = l.incoming.Folder()
	if err != nil {
		return "", fmt.Errorf(pendingFailure, err)
	}
	return dir, nil
}

func (l *directory) entryOf(
	ctx context.Context,
	path string,
) Entry {
	if incoming.IsUninstallRequest(path) {
		return requestEntry(path)
	}
	unpacked, err := l.unpacker.Inspect(ctx, path)
	if err != nil {
		return Entry{Path: path, Kind: QueuedPackage, Invalid: err}
	}
	return Entry{
		Path:    path,
		Kind:    QueuedPackage,
		ID:      unpacked.ID,
		Release: releaseOf(unpacked.Version, unpacked.Digest),
	}
}

func requestEntry(
	path string,
) (
	entry Entry,
) {
	entry.Path = path
	entry.Kind = QueuedUninstall
	request, err := incoming.ReadUninstallRequest(path)
	if err != nil {
		entry.Invalid = err
		return entry
	}
	entry.Release = releaseOf(request.Version, request.Digest)
	entry.ID, entry.Invalid = extension.NewID(request.ID)
	return entry
}

func releaseOf(
	version string,
	digest string,
) (
	release registry.Release,
) {
	release.Version = typed(release.Version, version)
	release.Digest = digest
	return release
}

func typed[T ~string](
	_ T,
	raw string,
) T {
	return T(raw)
}

const (
	recordsTable   = "registry_records"
	readOnlyQuery  = "mode=ro"
	tableExists    = "SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = ?"
	selectBodies   = "SELECT body FROM " + recordsTable
	recordsFailure = "extension: read records: %w"
	fileURLScheme  = "file"
)

func (l *directory) Records(
	ctx context.Context,
) (
	records []registry.Record,
	err error,
) {
	if _, err = os.Stat(l.database); errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf(recordsFailure, err)
	}
	records, err = l.readRecords(ctx)
	if err != nil {
		return nil, fmt.Errorf(recordsFailure, err)
	}
	for index := range records {
		l.tell(&records[index])
	}
	slices.SortFunc(records, byPosition)
	return records, nil
}

func (l *directory) tell(
	held *registry.Record,
) {
	dropped := len(l.carried) > 0 && !l.carried.Holds(held.ID)
	if dropped {
		held.Bundled = false
	}
	if l.carried.OnFromStart(held.ID) {
		held.Bundled = true
	}
}

func byPosition(
	a registry.Record,
	b registry.Record,
) int {
	return a.Position().Compare(b.Position())
}

func (l *directory) readRecords(
	ctx context.Context,
) (
	records []registry.Record,
	err error,
) {
	db, err := sql.Open(glebarez.DriverName, (&url.URL{Scheme: fileURLScheme, Path: l.database, RawQuery: readOnlyQuery}).String())
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	var present int
	err = db.QueryRowContext(ctx, tableExists, recordsTable).Scan(&present)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return scanRecords(ctx, db)
}

func scanRecords(
	ctx context.Context,
	db *sql.DB,
) (
	records []registry.Record,
	err error,
) {
	rows, err := db.QueryContext(ctx, selectBodies)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		var body []byte
		if err = rows.Scan(&body); err != nil {
			return nil, err
		}
		var held registry.Record
		if err = json.Unmarshal(body, &held); err != nil {
			return nil, err
		}
		records = append(records, held)
	}
	return records, rows.Err()
}
