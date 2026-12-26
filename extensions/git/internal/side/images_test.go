package side_test

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/side"
	"github.com/char2cs/crowbar/extensions/git/internal/side/fault"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
)

const (
	oldPixels = "\x89PNG\r\n\x1a\n\x00\x00old\n\x00\xff"
	newPixels = "\x89PNG\r\n\x1a\n\x00\x00new\r\n\x00\xfe\n"
)

func encoded(pixels string) *string {
	return text(base64.StdEncoding.EncodeToString([]byte(pixels)))
}

func commitFile(
	repo *fake.Repo,
	path string,
	content string,
) {
	repo.Write(path, content)
	repo.Git("add", path)
	repo.Git("commit", "--quiet", "-m", path)
}

type imagesCase struct {
	name    string
	setup   func(repo *fake.Repo)
	ref     func(repo *fake.Repo) string
	path    string
	oldPath string
	wantOld *string
	wantNew *string
	tooBig  bool
}

const hostFrameBytes = 256 * 1024

type paged struct {
	content *string
	tooBig  bool
}

func readPaged(
	t *testing.T,
	reader *side.Reader,
	dir string,
	ref string,
	path string,
	oldPath string,
	which string,
) paged {
	t.Helper()
	var content []byte
	offset := 0
	for {
		chunk, err := reader.Images(dir, ref, path, oldPath, which, offset)
		if err != nil {
			t.Fatalf("images: %v", err)
		}
		if chunk.Data == nil {
			return paged{tooBig: chunk.TooLarge}
		}
		content = append(content, decoded(t, *chunk.Data)...)
		if chunk.Next == 0 {
			return paged{content: text(base64.StdEncoding.EncodeToString(content))}
		}
		offset = chunk.Next
	}
}

func decoded(
	t *testing.T,
	data string,
) []byte {
	t.Helper()
	if len(data) >= hostFrameBytes-1024 {
		t.Fatalf("a piece of %d bytes does not fit a page message", len(data))
	}
	raw, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	return raw
}

func (tc imagesCase) runAll(t *testing.T) {
	eachKind(t, tc.run)
}

func (tc imagesCase) run(
	t *testing.T,
	kind workingKind,
) {
	t.Helper()
	repo := fake.NewRepo(t)
	tc.setup(repo)
	runner := side.NewExecGit(repo)
	reader := side.New(runner, kind.build(runner, &side.DiskFiles{}))
	ref := tc.ref(repo)
	old := readPaged(t, reader, repo.Dir(), ref, tc.path, tc.oldPath, "old")
	next := readPaged(t, reader, repo.Dir(), ref, tc.path, tc.oldPath, "new")
	if !same(old.content, tc.wantOld) || !same(next.content, tc.wantNew) {
		t.Fatalf("images = %v / %v", deref(old.content), deref(next.content))
	}
	if old.tooBig || next.tooBig != tc.tooBig {
		t.Fatalf("too large = %v / %v, want new %v", old.tooBig, next.tooBig, tc.tooBig)
	}
}

func TestImagesByChange(t *testing.T) {
	committed := func(repo *fake.Repo) { commitFile(repo, "logo.png", oldPixels) }
	cases := []imagesCase{
		{
			name: "modified has both",
			setup: func(repo *fake.Repo) {
				committed(repo)
				repo.Write("logo.png", newPixels)
			},
			ref: headRef, path: "logo.png",
			wantOld: encoded(oldPixels), wantNew: encoded(newPixels),
		},
		{
			name:  "untracked has only the new one",
			setup: func(repo *fake.Repo) { repo.Write("new.PNG", newPixels) },
			ref:   headRef, path: "new.PNG",
			wantNew: encoded(newPixels),
		},
		{
			name: "deleted has only the old one",
			setup: func(repo *fake.Repo) {
				committed(repo)
				repo.Git("rm", "--quiet", "logo.png")
			},
			ref: headRef, path: "logo.png",
			wantOld: encoded(oldPixels),
		},
		{
			name: "renamed with changes has both",
			setup: func(repo *fake.Repo) {
				committed(repo)
				repo.Git("mv", "logo.png", "mark.png")
				repo.Write("mark.png", newPixels)
			},
			ref: headRef, path: "mark.png", oldPath: "logo.png",
			wantOld: encoded(oldPixels), wantNew: encoded(newPixels),
		},
		{
			name: "committed range reads both revisions",
			setup: func(repo *fake.Repo) {
				committed(repo)
				commitFile(repo, "logo.png", newPixels)
				repo.Write("logo.png", "dirty")
			},
			ref: rangeRef, path: "logo.png",
			wantOld: encoded(oldPixels), wantNew: encoded(newPixels),
		},
		{
			name: "a text conversion does not rewrite the bytes",
			setup: func(repo *fake.Repo) {
				repo.Write(".gitattributes", "*.png diff=pixels\n")
				repo.Git("config", "diff.pixels.textconv", "wc -c")
				repo.Write("new.png", newPixels)
			},
			ref: headRef, path: "new.png",
			wantNew: encoded(newPixels),
		},
		{
			name:  "a file at the limit arrives in pieces",
			setup: func(repo *fake.Repo) { repo.Write("max.png", strings.Repeat("\x00p\n", side.MaxBytes/3)) },
			ref:   headRef, path: "max.png",
			wantNew: encoded(strings.Repeat("\x00p\n", side.MaxBytes/3)),
		},
		{
			name:  "over the limit",
			setup: func(repo *fake.Repo) { repo.Write("huge.png", strings.Repeat("x", oversize)) },
			ref:   headRef, path: "huge.png",
			tooBig: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.runAll)
	}
}

type imageType struct {
	path    string
	refused bool
}

func (tc imageType) run(t *testing.T) {
	repo := fake.NewRepo(t)
	runner := side.NewExecGit(repo)
	_, err := side.New(runner, side.NewGitWorking(runner)).Images(repo.Dir(), "HEAD", tc.path, "", "new", 0)
	if tc.refused {
		requireAs[fault.InvalidError](t, err)
		return
	}
	if err != nil {
		t.Fatalf("images: %v", err)
	}
}

func TestImagesAcceptTheImageTypes(t *testing.T) {
	cases := []imageType{
		{path: "a.png"},
		{path: "a.jpg"},
		{path: "a.JPEG"},
		{path: "a.gif"},
		{path: "a.webp"},
		{path: "a.svg"},
		{path: "a.bmp"},
		{path: "a.ico", refused: true},
		{path: "a.bin", refused: true},
		{path: "png", refused: true},
	}
	for _, tc := range cases {
		t.Run(tc.path, tc.run)
	}
}

func TestImagesRefuseWhatNamesNoPiece(t *testing.T) {
	cases := []struct {
		name   string
		which  string
		offset int
	}{
		{name: "no such side", which: "both"},
		{name: "before the file", which: "new", offset: -1},
		{name: "past the file", which: "new", offset: len(newPixels) + 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := fake.NewRepo(t)
			repo.Write("a.png", newPixels)
			runner := side.NewExecGit(repo)
			_, err := side.New(runner, side.NewGitWorking(runner)).Images(repo.Dir(), "HEAD", "a.png", "", tc.which, tc.offset)
			requireAs[fault.InvalidError](t, err)
		})
	}
}
