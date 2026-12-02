package kb

import (
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// MaxGuideFiles caps the files a guide's from may match (§4.7): a guide summarizes a topic, not a repository.
const MaxGuideFiles = 200

// MatchFrom lists the files under the working copy root that a guide's from globs match, sorted, as
// repository-relative paths with /. In a glob, * and ? stay within a name and ** matches any number of folders.
// Hidden files and folders are skipped and symlinks are not followed. A glob that leaves the repository, more
// than MaxGuideFiles matches, or none at all is an error that says why.
func MatchFrom(root string, from []string) ([]string, error) {
	seen := map[string]bool{}
	for _, raw := range from {
		pat := strings.TrimSpace(strings.ReplaceAll(raw, `\`, "/"))
		clean := path.Clean(pat)
		if pat == "" || path.IsAbs(pat) || filepath.IsAbs(raw) || strings.Contains(pat, ":") || clean == ".." || strings.HasPrefix(clean, "../") {
			return nil, fmt.Errorf("from %q must be a path inside the repository (relative, no ..)", raw)
		}
		parts := strings.Split(clean, "/")
		// Walk only from the part before the first glob character: a guide about Docs/setup never walks Content/.
		fixed := 0
		for fixed < len(parts) && !strings.ContainsAny(parts[fixed], "*?[") {
			fixed++
		}
		start := filepath.Join(root, filepath.FromSlash(strings.Join(parts[:fixed], "/")))
		if fixed == len(parts) {
			parts = append(parts, "**") // a plain folder means every file in it; a plain file still matches itself
		}
		err := filepath.WalkDir(start, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil // missing or unreadable: no match there
			}
			if p != start && strings.HasPrefix(d.Name(), ".") {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if d.IsDir() || !d.Type().IsRegular() {
				return nil
			}
			rel, err := filepath.Rel(root, p)
			if err != nil {
				return nil
			}
			rel = filepath.ToSlash(rel)
			if globMatch(parts, strings.Split(rel, "/")) {
				seen[rel] = true
				if len(seen) > MaxGuideFiles {
					return fs.SkipAll
				}
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	if len(seen) > MaxGuideFiles {
		return nil, fmt.Errorf("from matches more than %d files; narrow it to the docs the guide summarizes", MaxGuideFiles)
	}
	if len(seen) == 0 {
		return nil, fmt.Errorf("from %s matches no file in the working copy", strings.Join(from, ", "))
	}
	out := make([]string, 0, len(seen))
	for f := range seen {
		out = append(out, f)
	}
	sort.Strings(out)
	return out, nil
}

// globMatch matches path segments against pattern segments; "**" matches any number of segments. Case is
// ignored: on Windows a doc spelt differently is the same file.
func globMatch(pat, name []string) bool {
	for len(pat) > 0 {
		if pat[0] == "**" {
			for i := 0; i <= len(name); i++ {
				if globMatch(pat[1:], name[i:]) {
					return true
				}
			}
			return false
		}
		if len(name) == 0 {
			return false
		}
		if ok, _ := path.Match(strings.ToLower(pat[0]), strings.ToLower(name[0])); !ok {
			return false
		}
		pat, name = pat[1:], name[1:]
	}
	return len(name) == 0
}
