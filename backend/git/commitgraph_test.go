package git_test

import (
	"strings"
	"testing"

	"github.com/gastonlarap-a11y/coraflow/backend/bridge/jsonwire"
	"github.com/gastonlarap-a11y/coraflow/backend/git"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// commitAt commits everything at a given committer date. The fixture's clock is fixed, and the graph
// orders by committer date, so a test about "which branch is newer" has to set it per commit.
func (r *testRepo) commitAt(message, date string) {
	r.t.Helper()
	r.git("add", "-A")
	cmd := r.command([]string{"commit", "--quiet", "--no-verify", "--allow-empty", "-m", message})
	cmd.Env = append(cmd.Env, "GIT_COMMITTER_DATE="+date, "GIT_AUTHOR_DATE="+date)
	out, err := cmd.CombinedOutput()
	require.NoError(r.t, err, "commit %s: %s", message, out)
}

func summaries(commits []git.Commit) []string {
	out := make([]string, 0, len(commits))
	for _, commit := range commits {
		out = append(out, commit.Summary)
	}
	return out
}

// branchBehindMain is the shape behind "the graph always shows main": a branch checked out while
// main has moved on since it forked.
func branchBehindMain(t *testing.T) *testRepo {
	t.Helper()
	repo := newTestRepo(t)
	repo.write("README.md", "# Test\n")
	repo.commitAt("base", "2026-01-01T00:00:00+00:00")
	repo.git("branch", "feature")
	repo.write("main.txt", "main\n")
	repo.commitAt("main newer", "2026-01-03T00:00:00+00:00")
	repo.git("checkout", "--quiet", "feature")
	repo.write("feature.txt", "feature\n")
	repo.commitAt("feature work", "2026-01-02T00:00:00+00:00")
	return repo
}

func TestListCommitsScope(t *testing.T) {
	repo := branchBehindMain(t)

	t.Run("every ref starts with the newest commit of any branch", func(t *testing.T) {
		commits, err := git.ListCommits(ctx(t), repo.Path, true, 500)
		require.NoError(t, err)
		require.NoError(t, jsonwire.AssertNoNilSlices(commits))
		assert.Equal(t, []string{"main newer", "feature work", "base"}, summaries(commits))
	})

	t.Run("HEAD only starts at the checked-out branch and leaves main's work out", func(t *testing.T) {
		commits, err := git.ListCommits(ctx(t), repo.Path, false, 500)
		require.NoError(t, err)
		assert.Equal(t, []string{"feature work", "base"}, summaries(commits))
	})

	t.Run("a limit of one is HEAD itself", func(t *testing.T) {
		commits, err := git.ListCommits(ctx(t), repo.Path, false, 1)
		require.NoError(t, err)
		require.Len(t, commits, 1)
		head := strings.TrimSpace(repo.git("rev-parse", "HEAD"))
		assert.Equal(t, head, commits[0].ID)
	})
}

// A detached HEAD on a commit no branch holds — a commit made after checking out a tag or an old
// commit — used to vanish from "every ref", which walked only branches and remotes.
func TestListCommitsKeepsADetachedHeadInEveryRef(t *testing.T) {
	repo := newTestRepo(t)
	repo.write("README.md", "# Test\n")
	repo.commitAt("base", "2026-01-01T00:00:00+00:00")
	repo.git("tag", "v1")
	repo.write("main.txt", "main\n")
	repo.commitAt("main newer", "2026-01-03T00:00:00+00:00")
	repo.git("checkout", "--quiet", "--detach", "v1")
	repo.write("detached.txt", "detached\n")
	repo.commitAt("detached work", "2026-01-02T00:00:00+00:00")

	commits, err := git.ListCommits(ctx(t), repo.Path, true, 500)
	require.NoError(t, err)
	assert.Equal(t, []string{"main newer", "detached work", "base"}, summaries(commits))

	// The tag still labels its commit, and is still not a root of its own.
	base := commits[len(commits)-1]
	assert.Contains(t, base.Refs, "v1")
}

// An unborn HEAD is "no commits yet", not an error, in both scopes — HEAD as a root must not turn
// the empty repository into a failure.
func TestListCommitsOnAnEmptyRepository(t *testing.T) {
	repo := newTestRepo(t)
	for _, allRefs := range []bool{true, false} {
		commits, err := git.ListCommits(ctx(t), repo.Path, allRefs, 500)
		require.NoError(t, err)
		assert.Empty(t, commits)
		require.NoError(t, jsonwire.AssertNoNilSlices(commits))
	}
}
