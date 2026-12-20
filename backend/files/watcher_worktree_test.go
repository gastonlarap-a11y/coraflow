package files_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gastonlarap-a11y/coraflow/backend/bridge"
	"github.com/gastonlarap-a11y/coraflow/backend/files"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// gitIn runs git in a directory with the developer's own configuration kept out, as the git
// package's fixture does.
func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	home := t.TempDir()
	cmd := exec.CommandContext(t.Context(), "git", args...) //nolint:gosec // literal arguments
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"HOME="+home, "GIT_CONFIG_GLOBAL="+filepath.Join(home, "gitconfig"), "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com",
	)
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "git %s: %s", strings.Join(args, " "), out)
	return string(out)
}

// linkedWorktree makes a repository with one commit and a linked worktree of it on branch `wt-a`,
// with `wt-b` at the same commit: switching between the two changes no file of the working tree.
func linkedWorktree(t *testing.T) (main, worktree string) {
	t.Helper()
	root := t.TempDir()
	main = filepath.Join(root, "main")
	worktree = filepath.Join(root, "wt")
	require.NoError(t, os.MkdirAll(main, 0o750))
	gitIn(t, main, "init", "--quiet", "--initial-branch=main")
	write(t, main, "README.md", "# Test\n")
	gitIn(t, main, "add", "-A")
	gitIn(t, main, "commit", "--quiet", "-m", "initial")
	gitIn(t, main, "branch", "wt-b")
	gitIn(t, main, "worktree", "add", "--quiet", "-b", "wt-a", worktree)
	return main, worktree
}

// quiet waits out whatever starting the watch and building the fixture reported, and returns the
// count from there.
func quiet(recorder *bridge.RecordingEmitter) int {
	time.Sleep(700 * time.Millisecond)
	return changeEvents(recorder)
}

// FILE-012: in a linked worktree `.git` is a file, and HEAD, the index and HEAD's log live in the
// worktree's own git directory under the main repository's `.git/worktrees/`. A switch to a branch
// with the same tree changes no file under the watched folder, so it was never reported and the
// branch on screen stayed the old one.
func TestASwitchInALinkedWorktreeIsReported(t *testing.T) {
	_, worktree := linkedWorktree(t)
	recorder := startWatching(t, worktree)
	before := quiet(recorder)

	gitIn(t, worktree, "checkout", "--quiet", "wt-b")

	assert.True(t, waitFor(t, 2*time.Second, func() bool { return changeEvents(recorder) > before }),
		"a checkout in a worktree must refresh the project open on it")
}

// A commit that adds no file moves `refs/heads/<branch>` in the common directory — not in the
// worktree's own one — and appends to the worktree's HEAD log.
func TestAnEmptyCommitInALinkedWorktreeIsReported(t *testing.T) {
	_, worktree := linkedWorktree(t)
	recorder := startWatching(t, worktree)
	before := quiet(recorder)

	gitIn(t, worktree, "commit", "--quiet", "--allow-empty", "-m", "nothing")

	assert.True(t, waitFor(t, 2*time.Second, func() bool { return changeEvents(recorder) > before }))
}

// Moving a branch the worktree is not on, from the main checkout, changes the graph of every ref
// that worktree shows: `refs/heads` is shared.
func TestABranchMovedElsewhereIsReportedInAWorktree(t *testing.T) {
	main, worktree := linkedWorktree(t)
	recorder := startWatching(t, worktree)
	before := quiet(recorder)

	gitIn(t, main, "commit", "--quiet", "--allow-empty", "-m", "on main")

	assert.True(t, waitFor(t, 2*time.Second, func() bool { return changeEvents(recorder) > before }))
}

// The common directory is watched for its refs only. What another worktree does to its own index —
// every agent's `git status` — and what lands in the object store are not this worktree's changes.
func TestAnotherWorktreesBookkeepingIsNotAChange(t *testing.T) {
	main, worktree := linkedWorktree(t)
	recorder := startWatching(t, worktree)
	before := quiet(recorder)

	common := filepath.Join(main, ".git")
	write(t, common, filepath.Join("worktrees", "other", "index"), "noise\n")
	write(t, common, filepath.Join("objects", "ab", "cdef"), "noise\n")
	write(t, common, "HEAD", "ref: refs/heads/main\n") // the main checkout's HEAD, not this one's

	time.Sleep(800 * time.Millisecond)
	assert.Equal(t, before, changeEvents(recorder))
}

// The extra directories go with the watch: after Stop, a change to the worktree's git directory
// reports nothing.
func TestStoppingAWorktreeWatchSilencesItsGitDirectories(t *testing.T) {
	requireWatcherSupported(t)
	_, worktree := linkedWorktree(t)

	recorder := &bridge.RecordingEmitter{}
	registry := files.NewWatcherRegistry(recorder)
	require.NoError(t, registry.Start(worktree))
	before := quiet(recorder)
	registry.Stop(worktree)

	gitIn(t, worktree, "checkout", "--quiet", "wt-b")
	gitIn(t, worktree, "commit", "--quiet", "--allow-empty", "-m", "after the stop")
	time.Sleep(700 * time.Millisecond)
	assert.Equal(t, before, changeEvents(recorder))
}

// In an ordinary repository `.git` is a folder inside the watched one, and a switch to a branch with
// the same tree was already reported: nothing is added for it, and that keeps working.
func TestASwitchInAnOrdinaryRepositoryIsReported(t *testing.T) {
	main, _ := linkedWorktree(t)
	recorder := startWatching(t, main)
	before := quiet(recorder)

	gitIn(t, main, "checkout", "--quiet", "wt-b")

	assert.True(t, waitFor(t, 2*time.Second, func() bool { return changeEvents(recorder) > before }))
}
