package extradirs

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// A rule names a Windows folder in the POSIX form Claude Code matches paths in (AGT-028).
func TestClaudeRoot(t *testing.T) {
	tests := []struct {
		name, path, goos, want string
		ok                     bool
	}{
		{"a POSIX path", "/Users/me/docs/", "darwin", "//Users/me/docs", true},
		{"a drive-letter path", `C:\Users\me\docs`, "windows", "//c/Users/me/docs", true},
		{"forward slashes and a trailing one", "d:/work/notes/", "windows", "//d/work/notes", true},
		{"a whole drive", `E:\`, "windows", "//e", true},
		{"a network share", `\\server\share\docs`, "windows", "", false},
		{"a path relative to a drive", `C:docs`, "windows", "", false},
		{"nothing", "", "windows", "", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root, ok := claudeRoot(test.path, test.goos)
			assert.Equal(t, test.want, root)
			assert.Equal(t, test.ok, ok)
		})
	}
}
