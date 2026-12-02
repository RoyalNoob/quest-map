package board

import (
	"fmt"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// Settings for project docs (§4.6) and guides (§4.7), written from the web UI's Settings.

// CleanRepoPath checks a path that must stay inside the repository (relative, no "..", no drive) and returns it
// cleaned with /. "" stays "".
func CleanRepoPath(raw string) (string, error) {
	s := strings.TrimSpace(strings.ReplaceAll(raw, `\`, "/")) // a path typed on Windows, on any server
	if s == "" {
		return "", nil
	}
	c := path.Clean(s)
	if path.IsAbs(c) || filepath.IsAbs(raw) || strings.Contains(c, ":") || c == ".." || strings.HasPrefix(c, "../") {
		return "", fmt.Errorf("%q must be a path inside the repository (relative, no ..)", raw)
	}
	return c, nil
}

// SetDocs sets the project's docs folder ("" turns docs off).
func (p *Project) SetDocs(folder string) error {
	c, err := CleanRepoPath(folder)
	if err != nil {
		return fmt.Errorf("docs folder: %w", err)
	}
	if c == "." {
		return fmt.Errorf("docs folder: name a folder inside the repository, not its root")
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.cfg.Docs = c
	return p.saveConfig()
}

// SetGuides replaces the project's guides. Each needs a title with letters or digits (unique as a page name)
// and at least one from path inside the repository; refresh is auto or manual.
func (p *Project) SetGuides(gs []Guide) error {
	var out []Guide
	seen := map[string]bool{}
	for i, g := range gs {
		g.Title = CleanName(g.Title, 120)
		g.Question = strings.TrimSpace(g.Question)
		g.Notes = strings.TrimSpace(g.Notes)
		id := g.ID()
		if id == "" {
			return fmt.Errorf("guide %d: the title needs letters or digits", i+1)
		}
		if seen[id] {
			return fmt.Errorf("guide %q: two guides would share the page %s", g.Title, id)
		}
		seen[id] = true
		var from []string
		for _, f := range g.From {
			c, err := CleanRepoPath(f)
			if err != nil {
				return fmt.Errorf("guide %q: from %w", g.Title, err)
			}
			if c != "" && !slices.Contains(from, c) {
				from = append(from, c)
			}
		}
		if len(from) == 0 {
			return fmt.Errorf("guide %q: from needs at least one path, e.g. Docs/setup/**", g.Title)
		}
		g.From = from
		switch r := strings.ToLower(strings.TrimSpace(g.Refresh)); r {
		case "", "auto":
			g.Refresh = ""
		case "manual":
			g.Refresh = "manual"
		default:
			return fmt.Errorf("guide %q: refresh %q: use auto or manual", g.Title, g.Refresh)
		}
		out = append(out, g)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(out) == 0 {
		p.cfg.KB = nil
	} else {
		p.cfg.KB = &KBConfig{Guides: out}
	}
	return p.saveConfig()
}
