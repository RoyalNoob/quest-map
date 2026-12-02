package mcpserver

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/RoyalNoob/quest-map/internal/board"
)

// TestDocsGraphDoneWhen is the M14 acceptance check (§11) for the data: the local graph of a doc (links,
// backlinks, parent and children, tasks with status, broken links), the depth 2 ring, one edge per pair, the
// orphans filter, the node cap, and nothing written to the repository.
func TestDocsGraphDoneWhen(t *testing.T) {
	f := newFixture(t)
	repo, commit := gitRepo(t, f)
	setDocs(t, f.p, "Docs")
	task := f.task(&board.Task{Title: "Parry window", Doer: board.Agent})
	art, err := f.b.CreateProject("art", "ART", "Art")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := art.Create(&board.Task{Title: "Arena textures"}, me, nil); err != nil {
		t.Fatal(err)
	}
	commit("Docs/README.md", "# Home\n\nSee [[design/combat]] and again [combat](design/combat.md), [[gone]].\n", "home")
	commit("Docs/design/combat.md", "# Combat\n\nArenas: [[level/arena]]. Work: [["+task+"]]. Elsewhere: [[ART-1]].\n", "combat")
	commit("Docs/level/arena.md", "# Arena\n", "arena")
	commit("Docs/lonely.md", "# Lonely\n", "lonely")
	a := Caller{ID: "claude-code:aaaa", Cwd: repo}

	ids := func(g DocsGraphOut) string {
		var out []string
		for _, n := range g.Nodes {
			out = append(out, n.ID)
		}
		sort.Strings(out)
		return strings.Join(out, " ")
	}
	edges := func(g DocsGraphOut) string {
		var out []string
		for _, e := range g.Edges {
			out = append(out, e.From+">"+e.To+"/"+e.Kind)
		}
		sort.Strings(out)
		return strings.Join(out, " ")
	}

	// Depth 1 around combat: its links (a doc, a task of this project, not ART-1 of another), its backlink and parent.
	g, err := f.svc.DocsGraph(a, DocsGraphIn{Doc: "combat", Depth: 1})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := ids(g), "doc:README doc:design/combat doc:level/arena task:"+task; got != want {
		t.Errorf("depth 1 nodes = %s, want %s", got, want)
	}
	if got, want := edges(g), "doc:README>doc:design/combat/child doc:README>doc:design/combat/link doc:design/combat>doc:level/arena/link doc:design/combat>task:"+task+"/link"; got != want {
		t.Errorf("depth 1 edges = %s\nwant %s", got, want)
	}
	for _, n := range g.Nodes {
		switch n.ID {
		case "doc:design/combat":
			if !n.Center || n.Title != "Combat" {
				t.Errorf("center = %+v", n)
			}
		case "task:" + task:
			if n.Title != "Parry window" || n.Status != "todo" {
				t.Errorf("task node = %+v", n)
			}
		case "doc:README":
			if !n.Index {
				t.Errorf("README not an index page: %+v", n)
			}
		}
	}

	// Depth 2 adds the next ring: the home page's broken link and its other child.
	g, _ = f.svc.DocsGraph(a, DocsGraphIn{Doc: "design/combat", Depth: 2})
	if got, want := ids(g), "broken:gone doc:README doc:design/combat doc:level/arena doc:lonely task:"+task; got != want {
		t.Errorf("depth 2 nodes = %s, want %s", got, want)
	}

	// The folder graph: every doc, edges only between them; orphans only and hide tasks.
	g, _ = f.svc.DocsGraph(a, DocsGraphIn{})
	if got := ids(g); got != "broken:gone doc:README doc:design/combat doc:level/arena doc:lonely task:"+task {
		t.Errorf("folder nodes = %s", got)
	}
	if g, _ = f.svc.DocsGraph(a, DocsGraphIn{Orphans: true, NoTasks: true}); ids(g) != "doc:lonely" {
		t.Errorf("orphans = %s", ids(g))
	}
	if g, _ = f.svc.DocsGraph(a, DocsGraphIn{Under: "design", NoTasks: true}); ids(g) != "doc:design/combat" || edges(g) != "" {
		t.Errorf("under design = %s / %s", ids(g), edges(g))
	}
	if _, err := f.svc.DocsGraph(a, DocsGraphIn{Doc: "nope"}); err == nil {
		t.Error("graph of a missing doc")
	}
	if s := gitOut(t, repo, "status", "--porcelain"); s != "" {
		t.Errorf("the graph wrote to the repository:\n%s", s)
	}

	// Over the cap: nothing drawn, the count said.
	for i := 0; i <= MaxGraphNodes; i++ {
		writeFile(t, repo, fmt.Sprintf("Docs/many/d%03d.md", i), "# x\n")
	}
	g, _ = f.svc.DocsGraph(a, DocsGraphIn{Under: "many"})
	if !g.Truncated || g.Total != MaxGraphNodes+1 || len(g.Nodes) != 0 {
		t.Errorf("cap = truncated %v total %d nodes %d", g.Truncated, g.Total, len(g.Nodes))
	}
}
