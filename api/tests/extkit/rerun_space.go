package extkit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/google/uuid"
)

const (
	spacesPath  = "/v1/spaces"
	spaceDirTag = "space-"
	nameKey     = "name"
	pathKey     = "path"
	idKey       = "id"

	tokenSpaceRoot = "{space.root}"
	tokenSpaceID   = "{space.id}"
	tokenThreadID  = "{thread.id}"
	tokenFolderID  = "{folder.id}"
	tokenFolderTid = "{folder.thread}"

	gitName  = "extkit"
	gitEmail = "extkit@crowbar.invalid"
)

var (
	ErrUnknownToken = errors.New("extkit: unknown seed token")
	ErrRepoEscape   = errors.New("extkit: repo path leaves the space root")
)

var gitEnv = []string{
	"GIT_CONFIG_GLOBAL=" + os.DevNull,
	"GIT_CONFIG_NOSYSTEM=1",
	"GIT_AUTHOR_NAME=" + gitName,
	"GIT_AUTHOR_EMAIL=" + gitEmail,
	"GIT_COMMITTER_NAME=" + gitName,
	"GIT_COMMITTER_EMAIL=" + gitEmail,
}

func createRepos(
	ctx context.Context,
	root string,
	repos []string,
) error {
	for _, repo := range repos {
		if !filepath.IsLocal(repo) {
			return fmt.Errorf("repo %s: %w", repo, ErrRepoEscape)
		}
		dir := filepath.Join(root, repo)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return fmt.Errorf("repo %s: %w", repo, err)
		}
		for _, args := range [][]string{
			{"init", "-q", "-b", "main"},
			{"-c", "commit.gpgsign=false", "commit", "-q", "--allow-empty", "-m", "init"},
		} {
			if err := runGit(ctx, dir, args); err != nil {
				return fmt.Errorf("repo %s: %w", repo, err)
			}
		}
	}
	return nil
}

func runGit(
	ctx context.Context,
	dir string,
	args []string,
) error {
	command := exec.CommandContext(ctx, "git", args...)
	command.Dir = dir
	command.Env = append(os.Environ(), gitEnv...)
	if output, err := command.CombinedOutput(); err != nil {
		return fmt.Errorf("git %s: %w: %s", args[len(args)-1], err, strings.TrimSpace(string(output)))
	}
	return nil
}

func rebindFolder(
	bound map[string]string,
	tree rerunTree,
	owner string,
) {
	folder, thread := tree.firstOwned(owner)
	delete(bound, tokenFolderID)
	delete(bound, tokenFolderTid)
	if folder != "" {
		bound[tokenFolderID] = folder
	}
	if thread != "" {
		bound[tokenFolderTid] = thread
	}
}

func (s *HarnessSession) createSpace(
	ctx context.Context,
) (
	space string,
	err error,
) {
	space, _, err = s.openSpaceDir(ctx)
	return space, err
}

func (s *HarnessSession) openSpaceDir(
	ctx context.Context,
) (
	space string,
	root string,
	err error,
) {
	root, err = os.MkdirTemp(s.home.Root, spaceDirTag+"*")
	if err != nil {
		return "", "", fmt.Errorf("create space: %w", err)
	}
	body := map[string]string{nameKey: filepath.Base(root), pathKey: root}
	var created struct {
		ID string `json:"id"`
	}
	if err = s.client.Call(ctx, http.MethodPost, spacesPath, body, &created); err != nil {
		return "", "", fmt.Errorf("create space: %w", err)
	}
	return created.ID, root, nil
}

func (s *HarnessSession) pendThreads(
	ctx context.Context,
	space string,
	prompts []string,
) (
	last string,
	err error,
) {
	for _, prompt := range prompts {
		body := map[string]string{idKey: uuid.NewString(), promptKey: prompt}
		var created struct {
			ID string `json:"id"`
		}
		if err = s.client.Call(ctx, http.MethodPost, fmt.Sprintf(threadsPathFormat, space), body, &created); err != nil {
			return "", fmt.Errorf("pend thread in %s: %w", space, err)
		}
		last = created.ID
	}
	return last, nil
}

func (s *HarnessSession) seedSpace(
	ctx context.Context,
	subject RerunSubject,
) (
	space string,
	err error,
) {
	space, root, err := s.openSpaceDir(ctx)
	if err != nil {
		return "", err
	}
	if err = createRepos(ctx, root, subject.Repos); err != nil {
		return "", fmt.Errorf("seed space %s: %w", space, err)
	}
	bound := map[string]string{tokenSpaceID: space, tokenSpaceRoot: root}
	thread, err := s.pendThreads(ctx, space, subject.Pending)
	if err != nil {
		return "", err
	}
	if thread != "" {
		bound[tokenThreadID] = thread
	}
	for _, seed := range subject.Seed {
		seed.SpaceID = space
		if seed, err = resolveSeed(seed, bound); err != nil {
			return "", fmt.Errorf("seed space %s: %w", space, err)
		}
		if _, err = s.Act(ctx, subject.ID, seed); err != nil {
			return "", fmt.Errorf("seed space %s: %w", space, err)
		}
		tree, treeErr := s.tree(ctx, space)
		if treeErr != nil {
			return "", fmt.Errorf("seed space %s: %w", space, treeErr)
		}
		rebindFolder(bound, tree, subject.ID)
	}
	return space, nil
}

func resolveSeed(
	seed HarnessAction,
	bound map[string]string,
) (
	resolved HarnessAction,
	err error,
) {
	values, err := substituteTokens(string(seed.Values), bound)
	if err != nil {
		return HarnessAction{}, fmt.Errorf("values of %s: %w", seed.ID, err)
	}
	if len(seed.Values) > 0 {
		seed.Values = json.RawMessage(values)
	}
	if seed.ThreadID, err = substituteTokens(seed.ThreadID, bound); err != nil {
		return HarnessAction{}, fmt.Errorf("thread of %s: %w", seed.ID, err)
	}
	return seed, nil
}

func substituteTokens(
	text string,
	bound map[string]string,
) (
	resolved string,
	err error,
) {
	var pairs []string
	for _, token := range placeholderTokens(text) {
		value, known := bound[token]
		if !known {
			return "", fmt.Errorf("token %s: %w", token, ErrUnknownToken)
		}
		quoted, marshalErr := json.Marshal(value)
		if marshalErr != nil {
			return "", fmt.Errorf("token %s: %w", token, marshalErr)
		}
		pairs = append(pairs, token, strings.Trim(string(quoted), `"`))
	}
	return strings.NewReplacer(pairs...).Replace(text), nil
}

func (s *HarnessSession) ensureOn(
	ctx context.Context,
	subject RerunSubject,
) error {
	held, err := s.List(ctx)
	if err != nil {
		return fmt.Errorf("ensure on %s: %w", subject.ID, err)
	}
	listed := slices.ContainsFunc(held, func(entry HarnessInstalled) bool { return entry.ID == subject.ID })
	if !listed {
		if _, err = s.Install(ctx, subject.Package); err != nil {
			return fmt.Errorf("ensure on %s: %w", subject.ID, err)
		}
	}
	if err = s.Enable(ctx, subject.ID); err != nil {
		return fmt.Errorf("ensure on %s: %w", subject.ID, err)
	}
	return nil
}

func (s *HarnessSession) actionFor(
	ctx context.Context,
	subject RerunSubject,
	id string,
	space string,
) (
	action HarnessAction,
	err error,
) {
	tree, err := s.tree(ctx, space)
	if err != nil {
		return HarnessAction{}, err
	}
	folder, thread := tree.firstOwned(subject.ID)
	return HarnessAction{
		ID:       id,
		Values:   subject.Inputs[id],
		Origin:   OriginUser,
		SpaceID:  space,
		FolderID: folder,
		ThreadID: thread,
	}, nil
}

func placeholderTokens(
	text string,
) (
	tokens []string,
) {
	for start := strings.IndexByte(text, '{'); start >= 0; start = strings.IndexByte(text, '{') {
		text = text[start:]
		end := strings.IndexByte(text, '}')
		if end < 0 {
			return tokens
		}
		if isPlaceholder(text[1:end]) {
			tokens = append(tokens, text[:end+1])
		}
		text = text[1:]
	}
	return tokens
}

func isPlaceholder(
	inner string,
) (
	ok bool,
) {
	head, tail, found := strings.Cut(inner, ".")
	return found && isLowerWord(head) && isLowerWord(tail)
}

func isLowerWord(
	word string,
) (
	ok bool,
) {
	return word != "" && strings.Trim(word, "abcdefghijklmnopqrstuvwxyz") == ""
}
