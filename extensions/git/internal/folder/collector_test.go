package folder_test

import (
	"slices"
	"testing"
)

type ignoreCase struct {
	name  string
	files map[string]string
	want  []string
}

func TestIgnorePatternsFollowDevelopSources(t *testing.T) {
	tests := []ignoreCase{
		{
			name:  "root gitignore and exclude",
			files: map[string]string{repoRoot + "/.gitignore": "# c\n\nnode_modules/\n*.log\r\n", repoRoot + "/.git/info/exclude": "secret\n"},
			want:  []string{"secret", "node_modules/", "*.log", "!/.git/", "!/.git/**"},
		},
		{
			name:  "nested gitignore is rewritten",
			files: map[string]string{repoRoot + "/web/.gitignore": "dist\n/out\nsrc/gen\n!keep\n", repoRoot + "/a.txt": ""},
			want:  []string{"/web/**/dist", "/web/out", "/web/src/gen", "!/web/**/keep", "!/.git/", "!/.git/**"},
		},
		{
			name:  "ignored directories are not entered",
			files: map[string]string{repoRoot + "/.gitignore": "build/\n", repoRoot + "/build/.gitignore": "x\n"},
			want:  []string{"build/", "!/.git/", "!/.git/**"},
		},
		{
			name:  "nested ignore patterns skip nested directories",
			files: map[string]string{repoRoot + "/sub/.gitignore": "build/\n", repoRoot + "/sub/build/.gitignore": "x\n", repoRoot + "/sub/deep/build/.gitignore": "y\n"},
			want:  []string{"/sub/**/build/", "!/.git/", "!/.git/**"},
		},
		{
			name:  "double star patterns skip directories at any depth",
			files: map[string]string{repoRoot + "/.gitignore": "**/target/\n", repoRoot + "/a/b/target/.gitignore": "x\n"},
			want:  []string{"**/target/", "!/.git/", "!/.git/**"},
		},
		{
			name:  "git directory is not entered",
			files: map[string]string{repoRoot + "/.git/.gitignore": "x\n"},
			want:  []string{"!/.git/", "!/.git/**"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			runIgnore(t, test)
		})
	}
}

func runIgnore(
	t *testing.T,
	test ignoreCase,
) {
	t.Helper()
	w := newWorld()
	repo := w.addRepo()
	w.files = test.files
	requireNoError(t, w.service().Refresh(space, repo.Spec.Key))
	if got := w.patterns[repo.Spec.Key]; !slices.Equal(got, test.want) {
		t.Fatalf("patterns = %q, want %q", got, test.want)
	}
}

func TestIgnorePatternsPushedOnlyWhenTheyChange(t *testing.T) {
	w := newWorld()
	repo := w.addRepo()
	w.files[repoRoot+"/.gitignore"] = "a\n"
	service := w.service()
	requireNoError(t, service.Refresh(space, repo.Spec.Key))
	delete(w.patterns, repo.Spec.Key)
	requireNoError(t, service.Refresh(space, repo.Spec.Key))
	if _, pushed := w.patterns[repo.Spec.Key]; pushed {
		t.Fatal("unchanged patterns pushed again")
	}
	w.files[repoRoot+"/.gitignore"] = "b\n"
	requireNoError(t, service.Refresh(space, repo.Spec.Key))
	if got := w.patterns[repo.Spec.Key]; len(got) == 0 {
		t.Fatal("changed patterns not pushed")
	}
	requireText(t, w.patterns[repo.Spec.Key][0], "b")
}

func TestIgnorePatternsRefusedPushIsNotAnError(t *testing.T) {
	w := newWorld()
	repo := w.addRepo()
	w.pushErr = refusal()
	requireNoError(t, w.service().Refresh(space, repo.Spec.Key))
}
