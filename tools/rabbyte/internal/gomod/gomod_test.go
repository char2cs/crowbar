package gomod_test

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gomod"
)

func fixture(name string) string {
	return filepath.Join("testdata", name)
}

type moduleCase struct {
	name    string
	dir     string
	want    string
	wantErr bool
}

type replaceCase struct {
	name    string
	dir     string
	want    []gomod.Local
	wantErr bool
}

func assertModule(
	t *testing.T,
	test moduleCase,
) {
	t.Helper()
	got, err := gomod.Module(test.dir)
	if (err != nil) != test.wantErr {
		t.Fatalf("err = %v wantErr %v", err, test.wantErr)
	}
	if got != test.want {
		t.Errorf("got %q want %q", got, test.want)
	}
}

func assertReplaces(
	t *testing.T,
	test replaceCase,
) {
	t.Helper()
	got, err := gomod.LocalReplaces(test.dir)
	if (err != nil) != test.wantErr {
		t.Fatalf("err = %v wantErr %v", err, test.wantErr)
	}
	if !slices.Equal(got, test.want) {
		t.Errorf("got %v want %v", got, test.want)
	}
}

func TestModule(t *testing.T) {
	tests := []moduleCase{
		{name: "plain", dir: fixture("plain"), want: "example.com/plain"},
		{name: "quoted", dir: fixture("blockreplace"), want: "example.com/block"},
		{name: "no module line", dir: fixture("nomodule"), wantErr: true},
		{name: "no file", dir: fixture("absent"), wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertModule(t, test)
		})
	}
}

func TestModuleWithoutDeclarationIsSentinel(t *testing.T) {
	_, err := gomod.Module(fixture("nomodule"))
	if !errors.Is(err, gomod.ErrNoModule) {
		t.Errorf("err = %v want ErrNoModule", err)
	}
}

func TestLocalReplaces(t *testing.T) {
	tests := []replaceCase{
		{name: "block and single", dir: fixture("blockreplace"), want: []gomod.Local{{Line: 6, Path: "../x"}, {Line: 10, Path: "./vendored/w"}}},
		{name: "none", dir: fixture("plain")},
		{name: "no file", dir: fixture("absent"), wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertReplaces(t, test)
		})
	}
}
