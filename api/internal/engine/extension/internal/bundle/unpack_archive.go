package bundle

import (
	"archive/zip"
	"bytes"
	"io"
	"io/fs"
	"strings"
)

const (
	reasonUnsafeName = "unsafe file name"
	reasonDuplicate  = "listed twice in the archive"
	reasonNotRegular = "is not a regular file"
	reasonTooLarge   = "unpacks to more than %d bytes"
	reasonNoManifest = "the archive has no " + manifestName
	backslash        = `\`
)

func unzip(
	raw []byte,
) (
	archive map[string][]byte,
	err error,
) {
	reader, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return nil, reject(packageKey, err.Error())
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
		return nil, rejectf(entry.Name, reasonTooLarge, maxUnpackedBytes)
	}
	file, err := entry.Open()
	if err != nil {
		return nil, reject(entry.Name, err.Error())
	}
	content, err = io.ReadAll(io.LimitReader(file, remaining+1))
	if err = joinClose(err, file); err != nil {
		return nil, reject(entry.Name, err.Error())
	}
	if int64(len(content)) > remaining {
		return nil, rejectf(entry.Name, reasonTooLarge, maxUnpackedBytes)
	}
	return content, nil
}

func checkEntry(
	entry *zip.File,
	taken map[string][]byte,
) error {
	if !fs.ValidPath(entry.Name) || strings.Contains(entry.Name, backslash) {
		return reject(entry.Name, reasonUnsafeName)
	}
	if !entry.Mode().IsRegular() {
		return reject(entry.Name, reasonNotRegular)
	}
	if _, repeated := taken[entry.Name]; repeated {
		return reject(entry.Name, reasonDuplicate)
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

func manifestOf(
	archive map[string][]byte,
) (
	[]byte,
	error,
) {
	data, present := archive[manifestName]
	if !present {
		return nil, reject(manifestName, reasonNoManifest)
	}
	return data, nil
}
