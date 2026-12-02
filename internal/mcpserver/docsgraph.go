package mcpserver

import (
	"strings"

	"github.com/RoyalNoob/quest-map/internal/board"
	"github.com/RoyalNoob/quest-map/internal/docs"
)

// The docs graph (spec §4.8): the links of the docs index drawn as nodes and edges. Read-only, nothing stored.

// MaxGraphNodes caps a graph: past it the UI draws nothing and asks for a smaller folder or a filter.
const MaxGraphNodes = 300

// DocsGraphIn picks the graph: local around Doc (Depth 1 or 2), else the folder Under ("" = every doc).
type DocsGraphIn struct {
	Project string
	Doc     string
	Depth   int
	Under   string
	Orphans bool // folder: only docs no other doc links to (folder pages left out: the outline reaches them)
	NoTasks bool // folder: leave tasks out
}

// GraphNode is a doc, a task or a broken link. ID is "doc:<id>", "task:<ID>" or "broken:<raw>".
type GraphNode struct {
	ID     string `json:"id"`
	Kind   string `json:"kind"` // doc, task or broken
	Ref    string `json:"ref"`  // the doc id, task id or the link as written
	Title  string `json:"title"`
	Status string `json:"status,omitempty"` // tasks
	Index  bool   `json:"index,omitempty"`  // a folder's README or index page
	Center bool   `json:"center,omitempty"` // the doc a local graph is about
}

// GraphEdge is a link (from a doc to a doc, task or broken link) or an outline edge (parent → child).
type GraphEdge struct {
	From string `json:"from"`
	To   string `json:"to"`
	Kind string `json:"kind"` // link or child
}

// DocsGraphOut is the graph; when it has more than MaxGraphNodes nodes, Truncated is set, Total says how many
// and Nodes and Edges are empty.
type DocsGraphOut struct {
	Nodes     []GraphNode `json:"nodes"`
	Edges     []GraphEdge `json:"edges"`
	Truncated bool        `json:"truncated,omitempty"`
	Total     int         `json:"total,omitempty"`
}

// DocsGraph builds the docs graph of a project from its working copy, as docs_show reads it.
func (s *Service) DocsGraph(c Caller, in DocsGraphIn) (DocsGraphOut, error) {
	isTask := s.taskChecker()
	p, err := s.project(c, in.Project)
	if err != nil {
		return DocsGraphOut{}, err
	}
	_, _, set, err := s.docsSet(c, p)
	if err != nil {
		return DocsGraphOut{}, err
	}
	// Every doc's resolved links once, and the backlinks from them (LinkingTo per doc would be quadratic).
	links := map[string]docs.Linked{}
	back := map[string][]string{}
	for _, id := range set.IDs() {
		l := set.LinksOf(id, isTask)
		links[id] = l
		for _, t := range l.Links {
			if t.Doc != "" && !strings.EqualFold(t.Doc, id) {
				back[strings.ToLower(t.Doc)] = append(back[strings.ToLower(t.Doc)], id)
			}
		}
	}
	g := graphBuilder{set: set, p: p, nodes: map[string]int{}, edges: map[GraphEdge]bool{}}
	if in.Doc != "" {
		t, ok := set.Resolve("", strings.TrimSpace(in.Doc), func(string) bool { return false })
		e, found := set.Get(t.Doc)
		if !ok || !found {
			return DocsGraphOut{}, errorf("no doc %q in %s's docs", in.Doc, p.Key())
		}
		depth := min(max(in.Depth, 1), 2)
		g.doc(e.ID)
		g.out.Nodes[0].Center = true
		ring := []string{e.ID}
		seen := map[string]bool{strings.ToLower(e.ID): true}
		for d := 0; d < depth; d++ {
			var next []string
			reach := func(id string) {
				if !seen[strings.ToLower(id)] {
					seen[strings.ToLower(id)] = true
					next = append(next, id)
				}
			}
			for _, id := range ring {
				for _, n := range g.around(id, links[id], back[strings.ToLower(id)], true) {
					reach(n)
				}
			}
			ring = next
		}
	} else {
		under := strings.ToLower(strings.Trim(strings.ReplaceAll(in.Under, "\\", "/"), "/"))
		var ids []string
		for _, id := range set.IDs() {
			if under != "" && !strings.HasPrefix(strings.ToLower(id), under+"/") {
				continue
			}
			if in.Orphans && (len(back[strings.ToLower(id)]) > 0 || isIndexDoc(id)) {
				continue
			}
			ids = append(ids, id)
			g.doc(id)
		}
		g.noTasks = in.NoTasks
		for _, id := range ids {
			g.around(id, links[id], nil, false)
		}
	}
	if len(g.out.Nodes) > MaxGraphNodes {
		return DocsGraphOut{Nodes: []GraphNode{}, Edges: []GraphEdge{}, Truncated: true, Total: len(g.out.Nodes)}, nil
	}
	if g.out.Edges == nil {
		g.out.Edges = []GraphEdge{}
	}
	return g.out, nil
}

type graphBuilder struct {
	set     *docs.Set
	p       *board.Project
	nodes   map[string]int // node id → index in out.Nodes
	edges   map[GraphEdge]bool
	noTasks bool
	out     DocsGraphOut
}

func (g *graphBuilder) add(n GraphNode) string {
	if _, ok := g.nodes[n.ID]; !ok {
		g.nodes[n.ID] = len(g.out.Nodes)
		g.out.Nodes = append(g.out.Nodes, n)
	}
	return n.ID
}

func (g *graphBuilder) has(id string) bool { _, ok := g.nodes[id]; return ok }

func (g *graphBuilder) edge(from, to, kind string) {
	e := GraphEdge{From: from, To: to, Kind: kind}
	if from != to && !g.edges[e] {
		g.edges[e] = true
		g.out.Edges = append(g.out.Edges, e)
	}
}

func (g *graphBuilder) doc(id string) string {
	e, _ := g.set.Get(id)
	return g.add(GraphNode{ID: "doc:" + e.ID, Kind: "doc", Ref: e.ID, Title: e.Title, Index: isIndexDoc(e.ID)})
}

// isIndexDoc says whether a doc is a folder's README or index page.
func isIndexDoc(id string) bool {
	b := strings.ToLower(id[strings.LastIndex(id, "/")+1:])
	return b == "readme" || b == "index"
}

// around adds the links of doc id. With grow, the docs it reaches (links, backlinks, parent, children) become
// nodes and are returned for the next ring; without, only edges to docs already in the graph are drawn. Tasks
// of other projects are left out.
func (g *graphBuilder) around(id string, l docs.Linked, back []string, grow bool) []string {
	from := "doc:" + id
	var reached []string
	docEdge := func(other, kind string, fromOther bool) {
		if !grow && !g.has("doc:"+other) {
			return
		}
		to := g.doc(other)
		reached = append(reached, other)
		if fromOther {
			g.edge(to, from, kind)
		} else {
			g.edge(from, to, kind)
		}
	}
	for _, t := range l.Links {
		switch {
		case t.Doc != "":
			docEdge(t.Doc, "link", false)
		case t.Task != "" && !g.noTasks && strings.HasPrefix(t.Task, g.p.Key()+"-"):
			n := GraphNode{ID: "task:" + t.Task, Kind: "task", Ref: t.Task, Title: t.Task}
			if task, err := g.p.Get(t.Task); err == nil {
				n.Title, n.Status = task.Title, string(task.Status)
			}
			g.edge(from, g.add(n), "link")
		}
	}
	for _, raw := range l.Unresolved {
		g.edge(from, g.add(GraphNode{ID: "broken:" + raw, Kind: "broken", Ref: raw, Title: raw}), "link")
	}
	for _, b := range back {
		docEdge(b, "link", true)
	}
	if parent := g.set.Parent(id); parent != "" {
		docEdge(parent, "child", true)
	}
	for _, ch := range g.set.Children(id) {
		docEdge(ch, "child", false)
	}
	return reached
}
