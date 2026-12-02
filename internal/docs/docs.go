// Package docs reads a project's docs folder (spec §4.6): Markdown files in the project's repository, the
// single source of truth for design docs. It parses a doc's title, tags and links, and works out the outline
// (the folder tree), backlinks and unresolved links over a set of docs. quest-map never writes docs.
package docs

import (
	"bytes"
	"path"
	"regexp"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"
)

// bom is the UTF-8 byte order mark some editors put first.
const bom = "\xef\xbb\xbf"

// MaxSize is the largest doc file read; bigger files are skipped and named.
const MaxSize = 1 << 20

// Doc is what a docs file says.
type Doc struct {
	Title string
	Tags  []string
	Body  string   // the text after the front matter
	Links []string // raw targets: "design/combat", "RPG-40" from [[…]]; "./combat.md" style relative paths from Markdown links
}

// Parse reads a doc. id is its path in the docs folder without ".md"; it gives the title when the doc has none.
// Front matter is optional; when it does not parse, the whole file is the body.
func Parse(id string, data []byte) Doc {
	var d Doc
	body := data
	if rest, ok := bytes.CutPrefix(bytes.TrimPrefix(data, []byte(bom)), []byte("---")); ok && (bytes.HasPrefix(rest, []byte("\n")) || bytes.HasPrefix(rest, []byte("\r\n"))) {
		if fm, after, ok := cutFrontMatter(rest); ok {
			var meta struct {
				Title string `yaml:"title"`
				Tags  any    `yaml:"tags"`
			}
			if yaml.Unmarshal(fm, &meta) == nil {
				d.Title = strings.TrimSpace(meta.Title)
				switch t := meta.Tags.(type) {
				case []any:
					for _, v := range t {
						if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
							d.Tags = append(d.Tags, strings.TrimSpace(s))
						}
					}
				case string:
					for _, s := range strings.Split(t, ",") {
						if s = strings.TrimSpace(s); s != "" {
							d.Tags = append(d.Tags, s)
						}
					}
				}
				body = after
			}
		}
	}
	d.Body = string(body)
	text := stripCode(d.Body)
	if d.Title == "" {
		if m := heading.FindStringSubmatch(text); m != nil {
			d.Title = strings.TrimSpace(m[1])
		}
	}
	if d.Title == "" {
		d.Title = path.Base(id)
	}
	d.Links = links(text)
	return d
}

// cutFrontMatter splits "\n<yaml>\n---\n<body>" (rest starts after the opening "---").
func cutFrontMatter(rest []byte) (fm, body []byte, ok bool) {
	for i := 0; i < len(rest); {
		j := bytes.IndexByte(rest[i:], '\n')
		line := rest[i:]
		next := len(rest)
		if j >= 0 {
			line, next = rest[i:i+j], i+j+1
		}
		if i > 0 && strings.TrimRight(string(line), "\r ") == "---" {
			return rest[:i], rest[next:], true
		}
		i = next
	}
	return nil, nil, false
}

var (
	heading  = regexp.MustCompile(`(?m)^#\s+(.+?)\s*#*\s*$`)
	wikiLink = regexp.MustCompile(`\[\[([^\[\]|]+?)(?:\|[^\[\]]*)?\]\]`)
	mdLink   = regexp.MustCompile(`\]\(\s*<?([^()\s<>]+)>?(?:\s+"[^"]*")?\s*\)`)
	fence    = regexp.MustCompile("(?ms)^[ \t]*(```|~~~).*?^[ \t]*(```|~~~)[^\n]*$")
	span     = regexp.MustCompile("`[^`\n]*`")
	taskID   = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]*-[0-9]+$`)
	scheme   = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*:`)
)

// stripCode blanks code blocks and code spans: links and headings there are examples, not links.
func stripCode(s string) string {
	s = fence.ReplaceAllString(s, "")
	return span.ReplaceAllString(s, "")
}

// links lists a doc's link targets in order, each once: wiki links as written (without a #section), and
// Markdown links to .md files (relative, no scheme).
func links(text string) []string {
	var out []string
	seen := map[string]bool{}
	add := func(s string) {
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	for _, m := range wikiLink.FindAllStringSubmatch(text, -1) {
		t, _, _ := strings.Cut(m[1], "#")
		add(strings.TrimSpace(t))
	}
	for _, m := range mdLink.FindAllStringSubmatch(text, -1) {
		t, _, _ := strings.Cut(m[1], "#")
		if scheme.MatchString(t) || !strings.HasSuffix(strings.ToLower(t), ".md") {
			continue
		}
		if !strings.HasPrefix(t, "/") && !strings.HasPrefix(t, ".") {
			t = "./" + t // marks a Markdown link: relative to the linking doc, not a doc id
		}
		add(t)
	}
	return out
}

// Entry is a doc in a Set.
type Entry struct {
	ID    string   `json:"id"` // path in the docs folder without .md, with /
	Title string   `json:"title"`
	Tags  []string `json:"tags,omitempty"`
	Links []string `json:"-"` // raw targets
}

// Target is a resolved link: a doc id or a task id.
type Target struct {
	Doc  string `json:"doc,omitempty"`
	Task string `json:"task,omitempty"`
	Raw  string `json:"raw,omitempty"` // the link as written (LinksOf), so a viewer can map it back
}

// Set is every doc of one docs folder, for links, backlinks and the outline.
type Set struct {
	byID   map[string]*Entry   // lowercase id → entry (Windows and macOS file names ignore case)
	byBase map[string][]string // lowercase file name → ids, for [[combat]]
	ids    []string            // sorted
}

// NewSet indexes entries.
func NewSet(entries []Entry) *Set {
	s := &Set{byID: map[string]*Entry{}, byBase: map[string][]string{}}
	for i := range entries {
		e := &entries[i]
		k := strings.ToLower(e.ID)
		s.byID[k] = e
		b := path.Base(k)
		s.byBase[b] = append(s.byBase[b], e.ID)
		s.ids = append(s.ids, e.ID)
	}
	sort.Strings(s.ids)
	return s
}

// Get returns a doc by id (case ignored).
func (s *Set) Get(id string) (*Entry, bool) {
	e, ok := s.byID[strings.ToLower(strings.TrimSuffix(id, ".md"))]
	return e, ok
}

// IDs lists every doc id, sorted.
func (s *Set) IDs() []string { return s.ids }

// folderPage is the doc that stands for folder dir ("" is the top): its README or index.
func (s *Set) folderPage(dir string) (string, bool) {
	for _, n := range []string{"README", "index"} {
		id := n
		if dir != "" {
			id = dir + "/" + n
		}
		if e, ok := s.Get(id); ok {
			return e.ID, true
		}
	}
	return "", false
}

func isFolderPage(id string) bool {
	b := strings.ToLower(path.Base(id))
	return b == "readme" || b == "index"
}

// Parent is the doc a doc sits under in the outline: its folder's page, or for a folder page the page of the
// folder above. "" for a top-level doc.
func (s *Set) Parent(id string) string {
	dir := path.Dir(id)
	if dir == "." {
		dir = ""
	}
	if isFolderPage(id) {
		if dir == "" {
			return ""
		}
		dir = path.Dir(dir)
		if dir == "." {
			dir = ""
		}
	}
	for {
		if p, ok := s.folderPage(dir); ok && !strings.EqualFold(p, id) {
			return p
		}
		if dir == "" {
			return ""
		}
		if dir = path.Dir(dir); dir == "." {
			dir = ""
		}
	}
}

// Children lists the docs whose parent is id ("" for the top level), sorted.
func (s *Set) Children(id string) []string {
	var out []string
	for _, c := range s.ids {
		if strings.EqualFold(s.Parent(c), id) && !strings.EqualFold(c, id) {
			out = append(out, c)
		}
	}
	return out
}

// Resolve turns a raw link of doc from into a target. ok is false for an unresolved link. isTask says whether a
// task id exists on the board.
func (s *Set) Resolve(from, raw string, isTask func(string) bool) (Target, bool) {
	if strings.HasPrefix(raw, "./") || strings.HasPrefix(raw, "../") || strings.HasPrefix(raw, "/") {
		// A Markdown link: relative to the linking doc's folder (or to the docs folder with a leading /).
		p := strings.TrimSuffix(raw, path.Ext(raw))
		if !strings.HasPrefix(raw, "/") {
			p = path.Join(path.Dir(from), p)
		}
		p = strings.TrimPrefix(path.Clean("/"+p), "/")
		if e, ok := s.Get(p); ok {
			return Target{Doc: e.ID}, true
		}
		return Target{Doc: p}, false
	}
	if taskID.MatchString(raw) {
		id := strings.ToUpper(raw)
		return Target{Task: id}, isTask(id)
	}
	id := strings.Trim(strings.TrimSuffix(raw, ".md"), "/")
	if e, ok := s.Get(id); ok {
		return Target{Doc: e.ID}, true
	}
	if p, ok := s.folderPage(id); ok {
		return Target{Doc: p}, true
	}
	if ids := s.byBase[strings.ToLower(id)]; len(ids) == 1 {
		return Target{Doc: ids[0]}, true
	}
	return Target{Doc: id}, false
}

// Linked is a doc's links, resolved.
type Linked struct {
	Links      []Target `json:"links"`
	Unresolved []string `json:"unresolved"` // raw targets
}

// LinksOf resolves every link of a doc.
func (s *Set) LinksOf(id string, isTask func(string) bool) Linked {
	out := Linked{Links: []Target{}, Unresolved: []string{}}
	e, ok := s.Get(id)
	if !ok {
		return out
	}
	for _, raw := range e.Links {
		if strings.HasPrefix(raw, ".") {
			if p := path.Join(path.Dir(e.ID), raw); p == ".." || strings.HasPrefix(p, "../") {
				continue // a link to a repository file outside the docs folder: not a doc link
			}
		}
		if t, ok := s.Resolve(e.ID, raw, isTask); ok {
			t.Raw = raw
			out.Links = append(out.Links, t)
		} else {
			out.Unresolved = append(out.Unresolved, raw)
		}
	}
	return out
}

// LinkingTo lists the docs with a link to t, sorted.
func (s *Set) LinkingTo(t Target, isTask func(string) bool) []string {
	var out []string
	for _, id := range s.ids {
		for _, l := range s.LinksOf(id, isTask).Links {
			if (t.Doc != "" && strings.EqualFold(l.Doc, t.Doc)) || (t.Task != "" && l.Task == strings.ToUpper(t.Task)) {
				out = append(out, id)
				break
			}
		}
	}
	return out
}
