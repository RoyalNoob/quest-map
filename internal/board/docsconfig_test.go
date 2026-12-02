package board

import "testing"

// Repository paths typed on Windows use \; a server on Linux must read them the same way.
func TestCleanRepoPath(t *testing.T) {
	for in, want := range map[string]string{`Docs\`: "Docs", `Docs\setup\**`: "Docs/setup/**", " Docs/a/../b ": "Docs/b", "": ""} {
		if got, err := CleanRepoPath(in); err != nil || got != want {
			t.Errorf("CleanRepoPath(%q) = %q %v, want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{`..\x`, `C:\Docs`, "/etc", `\server\share`, ".."} {
		if got, err := CleanRepoPath(bad); err == nil {
			t.Errorf("CleanRepoPath(%q) = %q, want an error", bad, got)
		}
	}
}
