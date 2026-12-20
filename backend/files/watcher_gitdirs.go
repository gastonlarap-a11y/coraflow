package files

import (
	"os"
	"path/filepath"
	"strings"
)

// gitDirs are the git directories of a repository that lie outside its working tree (FILE-012).
//
// In an ordinary repository `.git` is a folder inside the watched one, and every change git makes
// there already arrives as an event: both fields stay empty and nothing is added to the watch.
//
// In a linked worktree `.git` is a file naming the worktree's own git directory — under the main
// repository's `.git/worktrees/` — which holds its HEAD, its index and HEAD's log, while the branches
// themselves live in the common directory everyone shares. A checkout to a branch with the same tree,
// or a commit that adds no file, changes neither the working tree nor anything under it, and the
// project open on that worktree went on showing the branch it had left.
type gitDirs struct {
	// private is the worktree's own git directory, canonical; "" when it lies inside the working
	// tree or there is none.
	private string
	// common is the directory with `refs/` and `packed-refs`, canonical; "" when it lies inside the
	// working tree, or when it is the private one (a submodule's git directory has no `commondir`).
	common string
}

// resolveGitDirs reads where a working tree's git directories are, from the files git itself
// writes: `.git` (`gitdir: <path>`) and, inside that directory, `commondir`.
//
// Read from disk rather than asked of `git rev-parse`: the watcher must start in the same call that
// asks for it, a child process per project switch buys nothing these two reads do not, and a folder
// that is no repository — which the watcher serves too — simply has neither file.
//
// root is the canonical working tree, which both results are compared against.
func resolveGitDirs(repoPath, root string) gitDirs {
	content, err := os.ReadFile(filepath.Join(repoPath, ".git")) //nolint:gosec // G304: the open project's own `.git` pointer file
	if err != nil {
		// A folder (an ordinary repository; reading a directory fails), or no `.git` at all.
		return gitDirs{}
	}
	pointer, found := strings.CutPrefix(strings.TrimSpace(string(content)), "gitdir:")
	if !found {
		return gitDirs{}
	}
	private := resolveFrom(repoPath, strings.TrimSpace(pointer))
	if private == "" {
		return gitDirs{}
	}

	common := ""
	if raw, err := os.ReadFile(filepath.Join(private, "commondir")); err == nil { //nolint:gosec // G304: git's own pointer, in the gitdir read above
		common = resolveFrom(private, strings.TrimSpace(string(raw)))
	}
	if common == private {
		common = ""
	}

	dirs := gitDirs{private: private, common: common}
	if holds(root, dirs.private) {
		dirs.private = ""
	}
	if holds(root, dirs.common) {
		dirs.common = ""
	}
	return dirs
}

// resolveFrom makes a path git wrote relative to base absolute and canonical; "" when it does not
// exist.
func resolveFrom(base, path string) string {
	if path == "" {
		return ""
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(base, path)
	}
	resolved, err := canonical(path)
	if err != nil {
		return ""
	}
	return resolved
}

// holds is `within` for directories that may be absent: an absent path ("") is held by anything,
// so it is never watched, and an absent dir holds nothing else.
func holds(dir, path string) bool {
	if path == "" {
		return true
	}
	return dir != "" && within(dir, path)
}

// strictlyUnder reports whether path lies under dir, not counting dir itself.
func strictlyUnder(dir, path string) bool {
	return dir != "" && strings.HasPrefix(path, dir+string(filepath.Separator))
}

// watchRoots are the directories to hand the OS watcher: the working tree, then whichever git
// directories lie outside it. The private directory is left out when the common one already holds
// it, as `.git/worktrees/<name>` always does: one recursive watch covers both, and two would deliver
// every event under it twice.
func (d gitDirs) watchRoots(root string) []string {
	roots := []string{root}
	if d.common != "" {
		roots = append(roots, d.common)
	}
	if d.private != "" && !holds(d.common, d.private) {
		roots = append(roots, d.private)
	}
	return roots
}

// isGitDirNoise reports whether an event inside one of the git directories says nothing about this
// working tree. Only paths under one of them reach it.
//
// The private directory counts whole, under the same three bookkeeping names `isNoise` drops. Of
// the common one only the branches count — `refs/` and `packed-refs`. Its objects are written by
// every commit and fetch, which also move a ref; its `worktrees/` holds every other worktree's
// index, rewritten by each of their `git status`; and its HEAD and logs are the main checkout's.
func (d gitDirs) isGitDirNoise(path string) bool {
	if path == d.private || path == d.common {
		return true
	}
	name := filepath.Base(path)
	if strings.HasSuffix(name, ".lock") || name == "FETCH_HEAD" || name == "COMMIT_EDITMSG" {
		return true
	}
	if strictlyUnder(d.private, path) {
		return false
	}
	if d.common == "" {
		return true
	}
	return !strictlyUnder(filepath.Join(d.common, "refs"), path) && path != filepath.Join(d.common, "packed-refs")
}

// inGitDirs reports whether a path lies inside one of the git directories outside the working tree.
func (d gitDirs) inGitDirs(path string) bool {
	return (d.private != "" && holds(d.private, path)) || (d.common != "" && holds(d.common, path))
}
