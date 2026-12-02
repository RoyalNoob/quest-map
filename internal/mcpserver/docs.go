package mcpserver

import (
	"fmt"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/RoyalNoob/quest-map/internal/board"
	"github.com/RoyalNoob/quest-map/internal/docs"
	"github.com/RoyalNoob/quest-map/internal/index"
	"github.com/RoyalNoob/quest-map/internal/kb"
)

// Project docs (spec §4.6): the docs folder in the project's repository is the single source of truth.
// quest-map reads it from a working copy – the caller's, when it is a copy of that repository, else the
// project's working folder – and never writes it. The REST API calls these with an empty Caller.

// DocsPlace is a project's docs folder in one working copy.
type DocsPlace struct {
	Root   string // working copy root
	Folder string // absolute docs folder
	Rel    string // docs folder relative to the root, with /
}

// DocsFolder finds the docs folder of p for the caller.
func (s *Service) DocsFolder(c Caller, p *board.Project) (DocsPlace, error) {
	cfg := p.Config()
	rel := strings.TrimSpace(strings.ReplaceAll(cfg.Docs, `\`, "/"))
	if rel == "" {
		return DocsPlace{}, errorf("project %s has no docs folder: set docs = \"Docs\" (a folder in its repository) in its project.toml", p.Key())
	}
	rel = path.Clean(rel)
	if path.IsAbs(rel) || filepath.IsAbs(cfg.Docs) || rel == ".." || strings.HasPrefix(rel, "../") || strings.Contains(rel, ":") {
		return DocsPlace{}, errorf("docs = %q in %s's project.toml must be a folder inside the repository (relative, no ..)", cfg.Docs, p.Key())
	}
	dir := s.linkedCwd(c, p.Slug())
	if dir != "" && cfg.DocsRepo != "" {
		want, _ := s.vcs.NormalizeKey(cfg.DocsRepo)
		match := false
		for _, k := range s.vcs.Keys(dir) {
			match = match || k == want
		}
		if !match {
			dir = ""
		}
	}
	if dir == "" {
		dir, _ = s.Workdir(p.Slug())
	}
	root := workRoot(dir)
	if root == "" {
		return DocsPlace{}, errorf("no working copy of %s's repository to read docs from: work in one, or set the project's working folder in Settings", p.Key())
	}
	place := DocsPlace{Root: root, Folder: filepath.Join(root, filepath.FromSlash(rel)), Rel: rel}
	if fi, err := os.Stat(place.Folder); err != nil || !fi.IsDir() {
		return DocsPlace{}, errorf("%s has no %s folder (docs in %s's project.toml)", root, rel, p.Key())
	}
	return place, nil
}

// docsSet reads the docs folder and indexes its links.
func (s *Service) docsSet(c Caller, p *board.Project) (DocsPlace, index.DocsScan, *docs.Set, error) {
	place, err := s.DocsFolder(c, p)
	if err != nil {
		return place, index.DocsScan{}, nil, err
	}
	scan, err := s.ix.SyncDocs(place.Folder)
	if err != nil {
		return place, scan, nil, err
	}
	return place, scan, docs.NewSet(scan.Entries), nil
}

// DocOut is a doc in a list.
type DocOut struct {
	ID    string   `json:"id"`
	Title string   `json:"title"`
	Tags  []string `json:"tags,omitempty"`
	Path  string   `json:"path"` // relative to the repository root
}

func docOut(place DocsPlace, e *docs.Entry) DocOut {
	return DocOut{ID: e.ID, Title: e.Title, Tags: e.Tags, Path: place.Rel + "/" + e.ID + ".md"}
}

// taskChecker says whether a task id is on the board (archived tasks too), each id read once.
func (s *Service) taskChecker() func(string) bool {
	seen := map[string]bool{}
	return func(id string) bool {
		if v, ok := seen[id]; ok {
			return v
		}
		p, id2, err := s.projectOfID(id)
		ok := err == nil
		if ok {
			_, err = p.Get(id2)
			ok = err == nil
		}
		seen[id] = ok
		return ok
	}
}

// ---- docs_find ----

// DocsFindIn is the input of docs_find.
type DocsFindIn struct {
	Query   string `json:"query,omitempty" jsonschema:"free words; terms tag:x, under:folder, links:doc-or-task-id, unresolved:yes narrow it; empty lists every doc"`
	Project string `json:"project,omitempty" jsonschema:"project folder or key; default: the project linked to your working folder"`
}

// DocsFindOut is the reply of docs_find.
type DocsFindOut struct {
	Docs    []DocOut `json:"docs"`
	Folder  string   `json:"folder"`            // the docs folder read
	Skipped []string `json:"skipped,omitempty"` // docs over 1 MB, not read
}

// DocsFind searches the project's docs in the caller's working copy.
func (s *Service) DocsFind(c Caller, in DocsFindIn) (string, DocsFindOut, error) {
	isTask := s.taskChecker()
	p, err := s.project(c, in.Project)
	if err != nil {
		return "", DocsFindOut{}, err
	}
	place, scan, set, err := s.docsSet(c, p)
	if err != nil {
		return "", DocsFindOut{}, err
	}
	var words, tags []string
	var under, linksTo string
	unresolved := false
	for _, w := range strings.Fields(in.Query) {
		key, val, ok := strings.Cut(w, ":")
		switch k := strings.ToLower(key); {
		case ok && val != "" && k == "tag":
			tags = append(tags, val)
		case ok && val != "" && k == "under":
			under = strings.Trim(filepath.ToSlash(val), "/")
		case ok && val != "" && k == "links":
			linksTo = val
		case ok && k == "unresolved":
			unresolved = val == "yes"
		default:
			words = append(words, w)
		}
	}
	ids := set.IDs()
	if len(words) > 0 {
		if ids, err = s.ix.SearchDocs(place.Folder, words); err != nil {
			return "", DocsFindOut{}, err
		}
	}
	var linking map[string]bool
	if linksTo != "" {
		t, _ := set.Resolve("", linksTo, isTask)
		linking = map[string]bool{}
		for _, id := range set.LinkingTo(t, isTask) {
			linking[id] = true
		}
	}
	out := DocsFindOut{Docs: []DocOut{}, Folder: place.Folder, Skipped: scan.Skipped}
	for _, id := range ids {
		e, ok := set.Get(id)
		if !ok || (under != "" && !strings.HasPrefix(strings.ToLower(e.ID), strings.ToLower(under)+"/")) ||
			(linking != nil && !linking[e.ID]) || !hasTags(e.Tags, tags) ||
			(unresolved && len(set.LinksOf(e.ID, isTask).Unresolved) == 0) {
			continue
		}
		out.Docs = append(out.Docs, docOut(place, e))
	}
	var b strings.Builder
	limit := 50
	for i, d := range out.Docs {
		if i == limit {
			fmt.Fprintf(&b, "… and %d more; narrow the search.\n", len(out.Docs)-limit)
			break
		}
		fmt.Fprintf(&b, "%s: %s\n", d.ID, d.Title)
	}
	if len(out.Docs) > limit {
		out.Docs = out.Docs[:limit]
	}
	if len(scan.Skipped) > 0 {
		fmt.Fprintf(&b, "Not read (over 1 MB): %s\n", strings.Join(scan.Skipped, ", "))
	}
	if len(out.Docs) == 0 {
		return strings.TrimSpace("No doc matches in " + place.Folder + ".\n" + b.String()), out, nil
	}
	b.WriteString("Read one with docs_show. Docs are files in your repository: edit them there and commit as usual.")
	return b.String(), out, nil
}

func hasTags(have, want []string) bool {
	for _, w := range want {
		found := false
		for _, h := range have {
			found = found || strings.EqualFold(h, w)
		}
		if !found {
			return false
		}
	}
	return true
}

// ---- docs_show ----

// DocsShowIn is the input of docs_show.
type DocsShowIn struct {
	Doc     string `json:"doc" jsonschema:"doc id as docs_find lists it (its path in the docs folder without .md), or a file name when only one doc has it"`
	Project string `json:"project,omitempty" jsonschema:"project folder or key; default: the project linked to your working folder"`
}

// DocShowOut is a doc in full.
type DocShowOut struct {
	DocOut
	Body       string        `json:"body"`
	Parent     string        `json:"parent,omitempty"`
	Children   []string      `json:"children"`
	Links      []docs.Target `json:"links"`
	Backlinks  []string      `json:"backlinks"`
	Unresolved []string      `json:"unresolved"`
	EditURL    string        `json:"edit_url,omitempty"` // the file's edit page on the git host, when known
	File       string        `json:"-"`                  // absolute path, for Open in editor
}

// DocsShow returns a doc with its links, backlinks and place in the outline.
func (s *Service) DocsShow(c Caller, in DocsShowIn) (string, DocShowOut, error) {
	isTask := s.taskChecker()
	p, err := s.project(c, in.Project)
	if err != nil {
		return "", DocShowOut{}, err
	}
	place, _, set, err := s.docsSet(c, p)
	if err != nil {
		return "", DocShowOut{}, err
	}
	raw := strings.TrimSpace(in.Doc)
	t, ok := set.Resolve("", raw, func(string) bool { return false })
	e, found := set.Get(t.Doc)
	if !ok || !found {
		return "", DocShowOut{}, errorf("no doc %q in %s; docs_find lists them", raw, place.Folder)
	}
	file := filepath.Join(place.Folder, filepath.FromSlash(e.ID)+".md")
	data, err := os.ReadFile(file)
	if err != nil {
		return "", DocShowOut{}, err
	}
	d := docs.Parse(e.ID, data)
	l := set.LinksOf(e.ID, isTask)
	out := DocShowOut{DocOut: docOut(place, e), Body: d.Body, Parent: set.Parent(e.ID), Children: set.Children(e.ID),
		Links: l.Links, Unresolved: l.Unresolved, Backlinks: set.LinkingTo(docs.Target{Doc: e.ID}, isTask), File: file}
	out.Title, out.Tags = d.Title, d.Tags
	if out.Children == nil {
		out.Children = []string{}
	}
	if out.Backlinks == nil {
		out.Backlinks = []string{}
	}
	out.EditURL = s.editURL(place.Root, out.Path)
	var b strings.Builder
	fmt.Fprintf(&b, "%s: %s\nfile: %s\n", e.ID, out.Title, out.Path)
	if len(out.Tags) > 0 {
		fmt.Fprintf(&b, "tags: %s\n", strings.Join(out.Tags, ", "))
	}
	if out.Parent != "" {
		fmt.Fprintf(&b, "under: %s\n", out.Parent)
	}
	if len(out.Children) > 0 {
		fmt.Fprintf(&b, "children: %s\n", strings.Join(out.Children, ", "))
	}
	if len(out.Backlinks) > 0 {
		fmt.Fprintf(&b, "linked from: %s\n", strings.Join(out.Backlinks, ", "))
	}
	if len(out.Unresolved) > 0 {
		fmt.Fprintf(&b, "broken links: %s\n", strings.Join(out.Unresolved, ", "))
	}
	b.WriteString("\n" + d.Body)
	return strings.TrimRight(b.String(), "\n"), out, nil
}

// editURL is the edit page of a repository file on github.com or gitlab.com for the working copy's current
// branch, or "" (other hosts, Lore, a detached HEAD).
func (s *Service) editURL(root, rel string) string {
	branch := kb.Branch(root)
	if branch == "" {
		return ""
	}
	esc := func(p string) string {
		parts := strings.Split(p, "/")
		for i, x := range parts {
			parts[i] = url.PathEscape(x)
		}
		return strings.Join(parts, "/")
	}
	for _, k := range s.vcs.Keys(root) {
		hostPath, ok := strings.CutPrefix(k, "git:")
		if !ok {
			continue
		}
		host, repo, _ := strings.Cut(hostPath, "/")
		switch host {
		case "github.com":
			return "https://github.com/" + repo + "/edit/" + esc(branch) + "/" + esc(rel)
		case "gitlab.com":
			return "https://gitlab.com/" + repo + "/-/edit/" + esc(branch) + "/" + esc(rel)
		}
	}
	return ""
}

// DocsForTask lists the docs of the task's project that link to it, from the caller's working copy (nil when
// the project has no docs or no working copy to read them from).
func (s *Service) DocsForTask(c Caller, p *board.Project, id string) []DocOut {
	isTask := s.taskChecker()
	if p.Config().Docs == "" {
		return nil
	}
	place, _, set, err := s.docsSet(c, p)
	if err != nil {
		return nil
	}
	var out []DocOut
	for _, d := range set.LinkingTo(docs.Target{Task: id}, isTask) {
		if e, ok := set.Get(d); ok {
			out = append(out, docOut(place, e))
		}
	}
	return out
}
