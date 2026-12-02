package mcpserver

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/RoyalNoob/quest-map/internal/board"
	"github.com/RoyalNoob/quest-map/internal/index"
	"github.com/RoyalNoob/quest-map/internal/kb"
)

// Guides (spec §4.7): topics the host lists in project.toml, each kept as a knowledge base answer that
// summarizes docs. quest-map never writes a guide itself; a missing or stale guide gets one refresh task, and an
// agent writes the page through kb_write with guide set.

// guidesActor signs the refresh tasks the server opens on its own.
var guidesActor = board.Actor{Kind: "person", Name: "quest-map (guides)"}

// NewSuffix marks a matched file a guide page does not name yet: a doc added after the guide was written.
const NewSuffix = " (new)"

// GuideState is a configured guide and how its page stands.
type GuideState struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Question string   `json:"question,omitempty"`
	Notes    string   `json:"notes,omitempty"`
	From     []string `json:"from"`
	Manual   bool     `json:"manual,omitempty"`
	State    string   `json:"state"`             // fresh, stale, unknown, missing (no page) or problem
	Problem  string   `json:"problem,omitempty"` // why the guide cannot be checked: its from, or no working copy
	Changed  []string `json:"changed,omitempty"` // sources changed since the check; "(new)" for matched files the page lacks
	Files    []string `json:"files,omitempty"`   // what from matches now
	Task     string   `json:"task,omitempty"`    // the open refresh task
}

// findGuide returns the configured guide with id.
func findGuide(p *board.Project, id string) (board.Guide, bool) {
	for _, g := range p.Config().Guides() {
		if g.ID() == id {
			return g, true
		}
	}
	return board.Guide{}, false
}

// guideDir is the working copy a guide is checked in for the caller: the caller's when linked to the project,
// else the project's working folder.
func (s *Service) guideDir(c Caller, p *board.Project) string {
	if dir := s.linkedCwd(c, p.Slug()); dir != "" {
		return dir
	}
	dir, _ := s.Workdir(p.Slug())
	return dir
}

// guideFreshness adds to a guide page's freshness the files its from matches now that the page does not name:
// a doc added later makes the guide stale too.
func guideFreshness(f kb.Freshness, sources []board.Source, files []string) kb.Freshness {
	have := map[string]bool{}
	for _, s := range sources {
		if s.Path != "" {
			have[strings.ToLower(s.Path)] = true
		}
	}
	for _, file := range files {
		if !have[strings.ToLower(file)] {
			f.Changed = append(f.Changed, file+NewSuffix)
		}
	}
	if len(f.Changed) > 0 {
		f.Status, f.Reason = kb.Stale, ""
		sort.Strings(f.Changed)
	}
	return f
}

// GuideFreshness is the freshness of a guide page for the working copy dir: kb.Check plus docs added under its
// from. Pages of guides no longer configured are ordinary answers.
func (s *Service) GuideFreshness(p *board.Project, row index.PageRow, f kb.Freshness, dir string) kb.Freshness {
	g, ok := findGuide(p, row.Guide)
	if row.Guide == "" || !ok {
		return f
	}
	root := workRoot(dir)
	if root == "" {
		return f
	}
	files, err := kb.MatchFrom(root, g.From)
	if err != nil {
		return f
	}
	return guideFreshness(f, row.Sources, files)
}

// openGuideTasks maps guide id → the open (not done) refresh task of a project.
func (s *Service) openGuideTasks(p *board.Project) map[string]string {
	out := map[string]string{}
	rows, err := s.ix.FindString("label:kb", index.FindOptions{Project: p.Slug()})
	if err != nil {
		return out
	}
	for _, r := range rows {
		if id := r.Custom["guide"]; id != "" && r.Status != string(board.Done) {
			if cur, ok := out[id]; !ok || r.ID < cur {
				out[id] = r.ID
			}
		}
	}
	return out
}

// Guides lists the project's guides and how each stands in the caller's working copy.
func (s *Service) Guides(c Caller, p *board.Project) []GuideState {
	dir := s.guideDir(c, p)
	root := workRoot(dir)
	tasks := s.openGuideTasks(p)
	var out []GuideState
	for _, g := range p.Config().Guides() {
		st := GuideState{ID: g.ID(), Title: g.Title, Question: g.Question, Notes: g.Notes, From: g.From, Manual: g.Manual(), Task: tasks[g.ID()]}
		if st.ID == "" {
			st.State, st.Problem = "problem", "the guide's title makes no page name; use letters or digits"
			out = append(out, st)
			continue
		}
		if root == "" {
			st.State, st.Problem = "problem", "no working copy of the repository: set the project's working folder in Settings"
			out = append(out, st)
			continue
		}
		files, err := kb.MatchFrom(root, g.From)
		if err != nil {
			st.State, st.Problem = "problem", err.Error()
			out = append(out, st)
			continue
		}
		st.Files = files
		row, ok := s.pageRow(p, st.ID)
		if !ok || row.Retired {
			st.State = "missing"
			out = append(out, st)
			continue
		}
		f := guideFreshness(kb.Check(s.ix, row, dir), row.Sources, files)
		st.State, st.Changed = f.Status, f.Changed
		out = append(out, st)
	}
	return out
}

// RefreshGuides opens a refresh task for every auto guide of p that is missing or stale and has none open, and
// for the guide only (manual ones too) when only is set. It returns the tasks it created.
func (s *Service) RefreshGuides(p *board.Project, only string) ([]string, error) {
	var created []string
	var errs []error
	for _, st := range s.Guides(Caller{}, p) {
		if (only != "" && st.ID != only) || (only == "" && st.Manual) || st.Task != "" {
			continue
		}
		if st.State != "missing" && st.State != kb.Stale {
			if only != "" {
				return nil, errorf("guide %s is %s; it needs no refresh task%s", st.ID, st.State, problemText(st.Problem))
			}
			continue
		}
		t := &board.Task{Title: "Refresh guide: " + st.Title, Body: guideTaskBody(st), Status: board.Todo, Doer: board.Agent,
			Labels: []string{"kb"}, Custom: map[string]string{"guide": st.ID}}
		t, err := p.Create(t, guidesActor, nil)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		s.refresh(p, t)
		created = append(created, t.ID)
	}
	if only != "" && len(created) == 0 && len(errs) == 0 {
		for _, st := range s.Guides(Caller{}, p) {
			if st.ID == only && st.Task != "" {
				return nil, errorf("guide %s already has an open refresh task: %s", only, st.Task)
			}
		}
		return nil, errorf("no guide %s in %s's project.toml", only, p.Key())
	}
	return created, errors.Join(errs...)
}

func problemText(p string) string {
	if p == "" {
		return ""
	}
	return " (" + p + ")"
}

// guideTaskBody tells the agent what to write: the question, the notes, the docs, and the kb_write call.
func guideTaskBody(st GuideState) string {
	var b strings.Builder
	if st.State == "missing" {
		fmt.Fprintf(&b, "The guide **%s** has no page yet.\n\n", st.Title)
	} else {
		fmt.Fprintf(&b, "The guide **%s** is stale: its docs changed since it was written.\n\n", st.Title)
	}
	if st.Question != "" {
		fmt.Fprintf(&b, "Question it answers: %s\n\n", st.Question)
	}
	if st.Notes != "" {
		fmt.Fprintf(&b, "Notes from the host: %s\n\n", st.Notes)
	}
	if len(st.Changed) > 0 {
		b.WriteString("Changed since the last write:\n")
		for _, c := range st.Changed {
			fmt.Fprintf(&b, "- `%s`\n", c)
		}
		b.WriteString("\n")
	}
	b.WriteString("Read these docs (they are what `from` matches now) and summarize what an agent needs to know:\n")
	for _, f := range st.Files {
		fmt.Fprintf(&b, "- `%s`\n", f)
	}
	fmt.Fprintf(&b, "\nThen save it with `kb_write` with `guide: %q` and the summary as `body` (sources default to the files above), and move this task to review.\n", st.ID)
	return b.String()
}

// writeGuide fills a kb_write for a configured guide: title and question from the config, the page named after
// the guide, and sources that cover every file from matches in the caller's working copy.
func (s *Service) writeGuide(c Caller, p *board.Project, in *KBWriteIn) error {
	g, ok := findGuide(p, in.Guide)
	if !ok {
		var ids []string
		for _, x := range p.Config().Guides() {
			ids = append(ids, x.ID())
		}
		return errorf("no guide %q in %s's project.toml (guides: %s)", in.Guide, p.Key(), strings.Join(ids, ", "))
	}
	root := workRoot(s.linkedCwd(c, p.Slug()))
	if root == "" {
		return errorf("write guide %s from a working copy of %s's repository: the guide's sources are checked there", in.Guide, p.Key())
	}
	files, err := kb.MatchFrom(root, g.From)
	if err != nil {
		return errorf("guide %s: %s", in.Guide, err)
	}
	in.Page, in.Title, in.Question = p.Slug()+"/"+in.Guide, g.Title, g.Question
	if in.Sources == nil {
		in.Sources = files
		return nil
	}
	have := map[string]bool{}
	for _, src := range s.parseSources(c, in.Sources) {
		have[strings.ToLower(src.Path)] = true
	}
	var missing []string
	for _, f := range files {
		if !have[strings.ToLower(f)] {
			missing = append(missing, f)
		}
	}
	if len(missing) > 0 {
		return errorf("guide %s: sources leave out %s, which its from matches; add them (or leave sources out to use every matched file)", in.Guide, strings.Join(missing, ", "))
	}
	return nil
}

// RankGuides adds guide freshness to search results (dir gives the working copy per project) and orders them:
// configured guides that are not stale first, then other answers that are not stale, then stale pages.
func (s *Service) RankGuides(res []kb.Result, dir func(project string) string) []kb.Result {
	key := make([]int, len(res))
	for i := range res {
		r := &res[i]
		key[i] = 1
		if r.Guide != "" {
			if p, err := s.b.Project(r.Project); err == nil {
				if _, ok := findGuide(p, r.Guide); ok {
					r.Freshness = s.GuideFreshness(p, r.PageRow, r.Freshness, dir(r.Project))
					key[i] = 0
				}
			}
		}
		if r.Freshness.Status == kb.Stale {
			key[i] = 2
		}
	}
	idx := make([]int, len(res))
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(a, b int) bool { return key[idx[a]] < key[idx[b]] })
	out := make([]kb.Result, len(res))
	for i, j := range idx {
		out[i] = res[j]
	}
	return out
}
