package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const (
	genTestWorld   = "a:b/w"
	genRealWorldID = "crowbar:extension/extension"
	genPackageName = "bindings"
	genFixtureHead = "package a:b@1.0.0;\n"
)

func generateWit(
	t *testing.T,
	wit string,
) (output map[string]string) {
	t.Helper()
	contract := loadFixture(t, map[string]string{"pkg/a.wit": genFixtureHead + wit})
	files, err := Generate(contract, GenOptions{Package: genPackageName, World: genTestWorld})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	output = make(map[string]string, len(files))
	for _, file := range files {
		output[file.Name] = string(file.Content)
	}
	return output
}

func requireFragments(
	t *testing.T,
	output map[string]string,
	name string,
	wants []string,
) {
	t.Helper()
	text, found := output[name]
	if !found {
		t.Fatalf("file %s was not generated", name)
	}
	for _, want := range wants {
		if !strings.Contains(text, want) {
			t.Fatalf("%s lacks %q", name, want)
		}
	}
}

func fixtureType(
	t *testing.T,
	defs string,
	expr string,
) *WitType {
	t.Helper()
	wit := genFixtureHead + "interface i {\n" + defs + "\nf: func(x: " + expr + ");\n}"
	contract := loadFixture(t, map[string]string{"pkg/a.wit": wit})
	iface, found := contract.Interface("a:b/i@1.0.0")
	if !found {
		t.Fatal("interface i not found")
	}
	return iface.Funcs[0].Params[0].Type
}

func generateReal(t *testing.T) []GenFile {
	t.Helper()
	contract, err := LoadWit(os.DirFS(filepath.Join("..", "..")), "wit/crowbar-extension@1")
	if err != nil {
		t.Fatalf("LoadWit: %v", err)
	}
	files, err := Generate(contract, GenOptions{Package: genPackageName, World: genRealWorldID})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	return files
}

func writeFiles(
	t *testing.T,
	dir string,
	files []GenFile,
) {
	t.Helper()
	for _, file := range files {
		if err := os.WriteFile(filepath.Join(dir, file.Name), file.Content, 0o600); err != nil {
			t.Fatalf("write %s: %v", file.Name, err)
		}
	}
}

func TestGenerateBuildsRealWorld(t *testing.T) {
	dir, err := os.MkdirTemp(".", "gentmp")
	if err != nil {
		t.Fatalf("MkdirTemp: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	writeFiles(t, dir, generateReal(t))
	command := exec.CommandContext(t.Context(), "go", "build", "./"+dir)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("go build: %v\n%s", err, output)
	}
}

func TestGenerateIsDeterministic(t *testing.T) {
	first, second := generateReal(t), generateReal(t)
	for index := range first {
		if first[index].Name != second[index].Name || string(first[index].Content) != string(second[index].Content) {
			t.Fatalf("file %s differs between runs", first[index].Name)
		}
	}
}

type generateRejectsCase struct {
	name    string
	wit     string
	options GenOptions
}

func (tc generateRejectsCase) check(t *testing.T) {
	contract := loadFixture(t, map[string]string{"pkg/a.wit": genFixtureHead + tc.wit})
	if _, err := Generate(contract, tc.options); !errors.Is(err, ErrGen) {
		t.Fatalf("error = %v, want a generate error", err)
	}
}

func TestGenerateRejects(t *testing.T) {
	plain := "interface i { f: func(); }\nworld w { import i; }"
	cases := []generateRejectsCase{
		{name: "missing package", wit: plain, options: GenOptions{World: genTestWorld}},
		{name: "unknown world", wit: plain, options: GenOptions{Package: "p", World: "a:b/nope"}},
		{name: "exported resource", wit: "interface i { resource r { m: func(); } }\nworld w { export i; }", options: GenOptions{Package: "p", World: genTestWorld}},
		{name: "own handle lifted", wit: "interface i { resource r {} f: func(x: own<r>); }\nworld w { import i; }", options: GenOptions{Package: "p", World: genTestWorld}},
		{name: "borrow handle lowered", wit: "interface i { resource r {} f: func() -> borrow<r>; }\nworld w { import i; }", options: GenOptions{Package: "p", World: genTestWorld}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

func TestGenerateFileNames(t *testing.T) {
	var names []string
	for _, file := range generateReal(t) {
		names = append(names, file.Name)
	}
	joined := strings.Join(names, " ")
	for _, want := range []string{"abi_witbind.go", "codec_witbind.go", "world_witbind.go", "folders_witbind.go", "guest_witbind.go", "types_witbind.go", "tuple_witbind.go"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("files = %s, missing %s", joined, want)
		}
	}
}
