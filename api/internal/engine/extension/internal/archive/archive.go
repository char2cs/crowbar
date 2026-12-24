package archive

import (
	"archive/zip"
	"bytes"
	"io"
	"io/fs"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/layout"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
)

const (
	PackageKey = "package"

	unpackedMultiple = 4
	maxUnpackedBytes = unpackedMultiple * quota.MaxPackageBytes
	reasonOverLimit  = "larger than %d bytes"
	reasonNotZip     = "not a zip archive"
	reasonUnsafeName = "unsafe file name"
	reasonDuplicate  = "listed twice in the archive"
	reasonNotRegular = "is not a regular file"
	reasonTooLarge   = "unpacks to more than %d bytes"
	reasonNoManifest = "the archive has no " + layout.ManifestName
	backslash        = `\`
)

func Unzip(
	raw []byte,
) (
	archive map[string][]byte,
	err error,
) {
	reader, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return nil, Reject(PackageKey, reasonNotZip)
	}
	archive = make(map[string][]byte, len(reader.File))
	remaining := int64(maxUnpackedBytes)
	for _, entry := range reader.File {
		if entry.FileInfo().IsDir() {
			continue
		}
		content, err := readEntry(entry, archive, remaining)
		if err != nil {
			return nil, err
		}
		archive[entry.Name] = content
		remaining -= int64(len(content))
	}
	return archive, nil
}

func Listing(
	raw []byte,
) (
	members map[string][]byte,
	err error,
) {
	reader, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return nil, Reject(PackageKey, reasonNotZip)
	}
	members = make(map[string][]byte, len(reader.File))
	for _, entry := range reader.File {
		if entry.FileInfo().IsDir() {
			continue
		}
		if err = list(entry, members); err != nil {
			return nil, err
		}
	}
	return members, nil
}

func list(
	entry *zip.File,
	members map[string][]byte,
) (
	err error,
) {
	if entry.Name != layout.ManifestName {
		if err = checkEntry(entry, members); err != nil {
			return err
		}
		members[entry.Name] = nil
		return nil
	}
	content, err := readEntry(entry, members, maxUnpackedBytes)
	if err != nil {
		return err
	}
	members[entry.Name] = content
	return nil
}

func readEntry(
	entry *zip.File,
	taken map[string][]byte,
	remaining int64,
) (
	content []byte,
	err error,
) {
	if err = checkEntry(entry, taken); err != nil {
		return nil, err
	}
	if entry.FileInfo().Size() > remaining {
		return nil, Rejectf(entry.Name, reasonTooLarge, maxUnpackedBytes)
	}
	file, err := entry.Open()
	if err != nil {
		return nil, Reject(entry.Name, err.Error())
	}
	content, err = io.ReadAll(io.LimitReader(file, remaining+1))
	if err = joinClose(err, file); err != nil {
		return nil, Reject(entry.Name, err.Error())
	}
	if int64(len(content)) > remaining {
		return nil, Rejectf(entry.Name, reasonTooLarge, maxUnpackedBytes)
	}
	return content, nil
}

func checkEntry(
	entry *zip.File,
	taken map[string][]byte,
) error {
	if !fs.ValidPath(entry.Name) || strings.Contains(entry.Name, backslash) {
		return Reject(entry.Name, reasonUnsafeName)
	}
	if !entry.Mode().IsRegular() {
		return Reject(entry.Name, reasonNotRegular)
	}
	if _, repeated := taken[entry.Name]; repeated {
		return Reject(entry.Name, reasonDuplicate)
	}
	return nil
}

func joinClose(
	err error,
	file io.Closer,
) error {
	closeErr := file.Close()
	if err != nil {
		return err
	}
	return closeErr
}

func ManifestOf(
	archive map[string][]byte,
) (
	[]byte,
	error,
) {
	data, present := archive[layout.ManifestName]
	if !present {
		return nil, Reject(layout.ManifestName, reasonNoManifest)
	}
	return data, nil
}
