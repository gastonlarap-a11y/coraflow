// Package extradirs is the folders an agent is handed besides the one it works in (AGT-028): what
// one is, and the rules that keep a CLI from changing the ones it may only read.
//
// Shared because two features hand them over and must agree — the agent consoles
// (`backend/terminal`) and the unattended turns (`backend/ai`) — and neither may import the other.
package extradirs

import (
	"runtime"
	"strings"
)

// Dir is one folder an agent can reach outside its working directory.
type Dir struct {
	Path string
	// Writable says the agent may change what is in it. False is the default a folder is saved
	// with: it is there to be read.
	Writable bool
}

// secretPatterns are the files of a handed-over folder no agent is to read, as gitignore patterns
// under the folder. Short on purpose: these are the names a credential is kept under by
// convention, not a scanner.
var secretPatterns = []string{
	"**/.env", "**/.env.*", "**/*.pem", "**/*.key", "**/id_rsa*", "**/.ssh*/**", "**/.aws/**",
}

// Secret reports whether a file of a handed-over folder, named by its slash-separated path under
// the folder, is one credentials are kept in by convention — the same names secretPatterns deny an
// agent, for code that reads such a folder itself (REVIEW-056). A committed template
// (`.env.example`) is not one.
func Secret(relative string) bool {
	lower := strings.ToLower(relative)
	for segment := range strings.SplitSeq(lower, "/") {
		if strings.HasPrefix(segment, ".ssh") || segment == ".aws" {
			return true
		}
	}
	base := lower[strings.LastIndex(lower, "/")+1:]
	switch {
	case strings.HasSuffix(base, ".pem"), strings.HasSuffix(base, ".key"), strings.HasPrefix(base, "id_rsa"):
		return true
	case base == ".env":
		return true
	case strings.HasPrefix(base, ".env."):
		for _, template := range []string{".example", ".sample", ".template", ".dist", ".defaults"} {
			if strings.HasSuffix(base, template) {
				return false
			}
		}
		return true
	}
	return false
}

// Paths are the folders' paths, in order.
func Paths(dirs []Dir) []string {
	paths := make([]string, 0, len(dirs))
	for _, dir := range dirs {
		paths = append(paths, dir.Path)
	}
	return paths
}

// Writable are the paths of the folders the agent may change, in order.
func Writable(dirs []Dir) []string {
	paths := make([]string, 0, len(dirs))
	for _, dir := range dirs {
		if dir.Writable {
			paths = append(paths, dir.Path)
		}
	}
	return paths
}

// ClaudeDeny answers the `permissions.deny` rules Claude Code is started with for dirs: no edit
// in a folder that is not writable, and no read of a credential file in any of them.
//
// `//path` is how a rule names an absolute path — a single slash is anchored to where the rule
// came from. A `Read` rule also stops the edit of what it names. Verified with Claude Code 2.1.337
// (2026-12-05): a file under a denied folder granted with `--add-dir` was read and its creation
// refused, while a second granted folder was written to.
//
// What a rule stops is the CLI's own file tools and the shell redirections it recognises — not a
// script that opens a file by itself. It protects against an edit, it is not a sandbox.
//
// On Windows the CLI matches a path in its POSIX form, `C:\Users\me` as `/c/Users/me`, and a rule is
// written the same way (code.claude.com/docs/en/permissions). A folder that has no such form — a
// network share — gets no rule: it is held to reading by its instructions alone (ClaudeHolds).
func ClaudeDeny(dirs []Dir) []string {
	rules := make([]string, 0, len(dirs)*(len(secretPatterns)+1))
	for _, dir := range dirs {
		root, ok := claudeRoot(dir.Path, runtime.GOOS)
		if !ok {
			continue
		}
		if !dir.Writable {
			rules = append(rules, "Edit("+root+"/**)")
		}
		for _, pattern := range secretPatterns {
			rules = append(rules, "Read("+root+"/"+pattern+")")
		}
	}
	return rules
}

// ClaudeHolds reports whether ClaudeDeny has rules for a folder at path.
func ClaudeHolds(path string) bool {
	_, ok := claudeRoot(path, runtime.GOOS)
	return ok
}

// claudeRoot is path as a Claude Code rule names it, `//` first, or false when it has no such form.
// goos is a parameter so the Windows spelling is tested on every platform.
func claudeRoot(path, goos string) (string, bool) {
	if goos != "windows" {
		return "/" + strings.TrimRight(path, "/"), true
	}
	slashed := strings.TrimRight(strings.ReplaceAll(path, `\`, "/"), "/")
	if len(slashed) < 2 || slashed[1] != ':' {
		return "", false
	}
	drive := strings.ToLower(slashed[:1])
	if drive < "a" || drive > "z" || (len(slashed) > 2 && slashed[2] != '/') {
		return "", false
	}
	return "//" + drive + slashed[2:], true
}

// AntigravityDeny answers the `permissions.deny` rules agy is started with for dirs: no write in a
// folder that is not writable. Never nil.
//
// A rule names the folder and holds for every file under it. Measured with agy 1.5.25
// (2026-12-07), the rule handed with `--settings` and the folder granted with `--add-dir`:
// creating a file in it was refused — "Permission denied for write_file(…/a.txt). Matches
// user-configured deny rule."
//
// There is no rule for the credential files ClaudeDeny keeps from being read: an agy rule takes no
// pattern inside a path, and agy asks by itself before it touches a `.env`. Like ClaudeDeny it is
// what the CLI's own file tool is held to, not a sandbox. Windows answers none: the form agy takes
// a drive-letter path in was never measured, and a rule that holds nothing must not be shown as one.
func AntigravityDeny(dirs []Dir) []string {
	rules := make([]string, 0, len(dirs))
	if !AntigravityHolds() {
		return rules
	}
	for _, dir := range dirs {
		if !dir.Writable {
			rules = append(rules, "write_file("+strings.TrimRight(dir.Path, "/")+")")
		}
	}
	return rules
}

// AntigravityHolds reports whether AntigravityDeny has rules on this platform.
func AntigravityHolds() bool { return runtime.GOOS != "windows" }
