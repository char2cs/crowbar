package process

import (
	"archive/zip"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/tests/extkit/build"
	"github.com/char2cs/crowbar/api/tests/extkit/manifest"
)

const (
	manifestName  = "crowbar.extension.yaml"
	sectionName   = "budget-copy"
	customSection = 0
	entryMode     = 0o600
	stageMode     = 0o700
)

var errNoManifest = errors.New("budget: the package has no manifest")

func copyPackages(
	source string,
	dir string,
	count int,
) (
	paths []string,
	err error,
) {
	entries, err := unpack(source)
	if err != nil {
		return nil, fmt.Errorf("copy package: %w", err)
	}
	for index := range count {
		path, copyErr := copyPackage(entries, filepath.Join(dir, fmt.Sprintf("copy%d", index)), index+1)
		if copyErr != nil {
			return nil, fmt.Errorf("copy package %d: %w", index+1, copyErr)
		}
		paths = append(paths, path)
	}
	return paths, nil
}

func unpack(
	source string,
) (
	entries map[string][]byte,
	err error,
) {
	archive, err := zip.OpenReader(source)
	if err != nil {
		return nil, fmt.Errorf("unpack %s: %w", source, err)
	}
	defer func() { err = errors.Join(err, archive.Close()) }()
	entries = map[string][]byte{}
	for _, entry := range archive.File {
		content, readErr := readEntry(entry)
		if readErr != nil {
			return nil, fmt.Errorf("unpack %s: %s: %w", source, entry.Name, readErr)
		}
		entries[entry.Name] = content
	}
	return entries, nil
}

func readEntry(
	entry *zip.File,
) (
	content []byte,
	err error,
) {
	reader, err := entry.Open()
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, reader.Close()) }()
	return io.ReadAll(reader)
}

func copyPackage(
	entries map[string][]byte,
	dir string,
	number int,
) (
	path string,
	err error,
) {
	written, found := entries[manifestName]
	if !found {
		return "", errNoManifest
	}
	source := filepath.Join(dir, manifestName)
	stage := filepath.Join(dir, "stage")
	if err = os.MkdirAll(stage, stageMode); err != nil {
		return "", err
	}
	if err = os.WriteFile(source, written, entryMode); err != nil {
		return "", err
	}
	declared, err := manifest.ReadManifest(source)
	if err != nil {
		return "", err
	}
	renamed := renamedManifest(string(written), declared.ID, fmt.Sprintf("%s-%d", declared.ID, number))
	if err = os.WriteFile(source, []byte(renamed), entryMode); err != nil {
		return "", err
	}
	if err = stageEntries(stage, entries, declared.Wasm, number); err != nil {
		return "", err
	}
	return build.Pack(source, stage, filepath.Join(dir, "out"))
}

func renamedManifest(
	manifest string,
	from string,
	to string,
) string {
	renamed := strings.Replace(manifest, "\nid: "+from+"\n", "\nid: "+to+"\n", 1)
	return strings.ReplaceAll(renamed, from+".", to+".")
}

func stageEntries(
	stage string,
	entries map[string][]byte,
	wasm string,
	number int,
) error {
	for name, content := range entries {
		if name == manifestName {
			continue
		}
		if name == wasm {
			content = distinct(content, number)
		}
		target := filepath.Join(stage, filepath.FromSlash(filepath.Clean("/"+name)))
		if err := os.MkdirAll(filepath.Dir(target), stageMode); err != nil {
			return err
		}
		if err := os.WriteFile(target, content, entryMode); err != nil {
			return err
		}
	}
	return nil
}

func distinct(
	wasm []byte,
	number int,
) []byte {
	body := binary.AppendUvarint(nil, uint64(len(sectionName)))
	body = append(body, sectionName...)
	body = binary.AppendUvarint(body, uint64(max(number, 0)))
	made := append(append([]byte{}, wasm...), customSection)
	made = binary.AppendUvarint(made, uint64(len(body)))
	return append(made, body...)
}
