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
	tokenFootered  = "{footer.folder}"

	repoDirMode = 0o700

	gitName  = "extkit"
	gitEmail = "extkit@crowbar.invalid"
)

var (
	ErrUnknownToken = errors.New("extkit: unknown seed token")
	ErrRepoEscape   = errors.New("extkit: repo path leaves the space root")
)

func gitEnv() []string {
	return append(os.Environ(),
		"GIT_CONFIG_GLOBAL="+os.DevNull,
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME="+gitName,
		"GIT_AUTHOR_EMAIL="+gitEmail,
		"GIT_COMMITTER_NAME="+gitName,
		"GIT_COMMITTER_EMAIL="+gitEmail,
	)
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
		if err := createRepo(ctx, filepath.Join(root, repo)); err != nil {
			return fmt.Errorf("repo %s: %w", repo, err)
		}
	}
	return nil
}

func createRepo(
	ctx context.Context,
	dir string,
) error {
	if err := os.MkdirAll(dir, repoDirMode); err != nil {
		return err
	}
	initial := exec.CommandContext(ctx, "git", "init", "-q", "-b", "main")
	commit := exec.CommandContext(ctx, "git", "-c", "commit.gpgsign=false", "commit", "-q", "--allow-empty", "-m", "init")
	for _, command := range []*exec.Cmd{initial, commit} {
		command.Dir, command.Env = dir, gitEnv()
		if output, err := command.CombinedOutput(); err != nil {
			return fmt.Errorf("git: %w: %s", err, strings.TrimSpace(string(output)))
		}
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
		body := threadBody(uuid.NewString(), "", prompt)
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
	space, _, err = s.seedBound(ctx, subject)
	return space, err
}

func (s *HarnessSession) seedBound(
	ctx context.Context,
	subject RerunSubject,
) (
	space string,
	bound map[string]string,
	err error,
) {
	space, root, err := s.openSpaceDir(ctx)
	if err != nil {
		return "", nil, err
	}
	if err = createRepos(ctx, root, subject.Repos); err != nil {
		return "", nil, fmt.Errorf("seed space %s: %w", space, err)
	}
	bound = map[string]string{tokenSpaceID: space, tokenSpaceRoot: root}
	thread, err := s.pendThreads(ctx, space, subject.Pending)
	if err != nil {
		return "", nil, err
	}
	if thread != "" {
		bound[tokenThreadID] = thread
	}
	if err = s.seedAll(ctx, subject.ID, space, subject.Seed, bound); err != nil {
		return "", nil, err
	}
	return space, bound, nil
}

func (s *HarnessSession) seedAll(
	ctx context.Context,
	extension string,
	space string,
	seeds []HarnessAction,
	bound map[string]string,
) (
	err error,
) {
	for _, seed := range seeds {
		seed.SpaceID = space
		if seed, err = resolveSeed(seed, bound); err != nil {
			return fmt.Errorf("seed space %s: %w", space, err)
		}
		if err = s.seedOne(ctx, extension, seed, bound); err != nil {
			return fmt.Errorf("seed space %s: %w", space, err)
		}
	}
	return nil
}

func (s *HarnessSession) seedOne(
	ctx context.Context,
	extension string,
	seed HarnessAction,
	bound map[string]string,
) (
	err error,
) {
	if seed.Footer {
		return s.seedFooter(ctx, extension, seed, bound)
	}
	if _, err = s.Act(ctx, extension, seed); err != nil {
		return err
	}
	tree, err := s.tree(ctx, seed.SpaceID)
	if err != nil {
		return err
	}
	rebindFolder(bound, tree, extension)
	return nil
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
	if seed.FolderID, err = substituteTokens(seed.FolderID, bound); err != nil {
		return HarnessAction{}, fmt.Errorf("folder of %s: %w", seed.ID, err)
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
	if err := s.ensureInstalled(ctx, subject); err != nil {
		return fmt.Errorf("ensure on %s: %w", subject.ID, err)
	}
	if err := s.Enable(ctx, subject.ID); err != nil {
		return fmt.Errorf("ensure on %s: %w", subject.ID, err)
	}
	return nil
}

func (s *HarnessSession) actionFor(
	ctx context.Context,
	subject RerunSubject,
	id string,
	space string,
	bound map[string]string,
) (
	action HarnessAction,
	err error,
) {
	tree, err := s.tree(ctx, space)
	if err != nil {
		return HarnessAction{}, err
	}
	folder, thread := tree.firstOwned(subject.ID)
	action = HarnessAction{
		ID:       id,
		Values:   subject.Inputs[id],
		Origin:   OriginUser,
		SpaceID:  space,
		FolderID: folder,
		ThreadID: thread,
	}
	call, declared := subject.Calls[id]
	if !declared {
		return action, nil
	}
	return resolveCall(action, call, bound)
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

func (s *HarnessSession) seedFooter(
	ctx context.Context,
	extension string,
	seed HarnessAction,
	bound map[string]string,
) (
	err error,
) {
	thread := uuid.NewString()
	body := map[string]any{
		idKey:      thread,
		surfaceKey: surfaceChat,
		footersKey: []footerSubmit{{Ext: extension, Submit: seed.ID, Values: seed.Values}},
	}
	if seed.FolderID != "" {
		body[folderKey] = seed.FolderID
	}
	path := fmt.Sprintf(threadsPathFormat, seed.SpaceID)
	if err = s.client.Call(ctx, http.MethodPost, path, body, nil); err != nil {
		return fmt.Errorf("submit %s of %s: %w", seed.ID, extension, err)
	}
	tree, err := s.settled(ctx, seed.SpaceID)
	if err != nil {
		return err
	}
	rebindFolder(bound, tree, extension)
	bound[tokenFolderTid] = thread
	for _, placement := range tree.Threads {
		if placement.Thread == thread {
			bound[tokenFolderID] = placement.Folder
			bound[tokenFootered] = placement.Folder
		}
	}
	return nil
}
