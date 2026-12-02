package docs

import (
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	d := Parse("design/combat", []byte(bom+"---\r\ntags: design, combat\r\n---\r\n# Combat\n\n[[pillars|the pillars]] [a](../x.md#s) [b](https://x.io/y.md) `[[no]]`\n"))
	if d.Title != "Combat" || strings.Join(d.Tags, ",") != "design,combat" || strings.Join(d.Links, ",") != "pillars,../x.md" {
		t.Errorf("parse = %+v", d)
	}
	if d := Parse("notes/plain", []byte("---\nnot: [closed\n---\nbody")); d.Title != "plain" || !strings.HasPrefix(d.Body, "---") {
		t.Errorf("bad front matter = %+v", d)
	}
	s := NewSet([]Entry{{ID: "README"}, {ID: "design/README"}, {ID: "design/combat", Links: []string{"../outside/../../x.md", "./combat.md"}}})
	if s.Parent("design/combat") != "design/README" || s.Parent("design/README") != "README" || s.Parent("README") != "" {
		t.Errorf("parents: %q %q", s.Parent("design/combat"), s.Parent("design/README"))
	}
	if l := s.LinksOf("design/combat", func(string) bool { return false }); len(l.Links) != 1 || len(l.Unresolved) != 0 {
		t.Errorf("links = %+v (a link leaving the docs folder is not a doc link)", l)
	}
}
