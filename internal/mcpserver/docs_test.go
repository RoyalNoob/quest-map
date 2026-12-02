package mcpserver

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/RoyalNoob/quest-map/internal/board"
	"github.com/RoyalNoob/quest-map/internal/kb"
)

// setDocs sets docs = folder in the project's project.toml.
func setDocs(t *testing.T, p *board.Project, folder string) {
	t.Helper()
	path := filepath.Join(p.Dir(), "project.toml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	data = regexp.MustCompile(`(?m)^docs = .*\n`).ReplaceAll(data, nil)
	if err := os.WriteFile(path, append([]byte("docs = \""+folder+"\"\n"), data...), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := p.ReloadConfig(); err != nil {
		t.Fatal(err)
	}
}

func writeFile(t *testing.T, root, rel, content string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	os.MkdirAll(filepath.Dir(path), 0o755)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func gitOut(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return string(out)
}

// TestProjectDocsDoneWhen is the M12 acceptance check (§11) for the agent side: docs are read from the
// caller's working copy (uncommitted files too), links resolve to docs and tasks with backlinks, unresolved
// links are named, a second working copy on another branch sees its own docs, and nothing is written.
func TestProjectDocsDoneWhen(t *testing.T) {
	f := newFixture(t)
	repo, commit := gitRepo(t, f)
	setDocs(t, f.p, "Docs")
	task := f.task(&board.Task{Title: "Combat feel pass", Doer: board.Agent})
	commit("Docs/README.md", "# Game design\n\nStart with [the pillars](design/pillars.md).\n", "docs")
	commit("Docs/design/pillars.md", "---\ntitle: Combat pillars\ntags: [design, combat]\n---\nEvery fight is readable. See [[enemy-roster]], [["+task+"]], [[missing-doc]] and [the code](../../Source/Other.cpp.md).\n\n```\n[[not-a-link]]\n```\n", "pillars")
	a := Caller{ID: "claude-code:aaaa", Cwd: repo}

	// A doc added by hand and not committed is found at once.
	writeFile(t, repo, "Docs/design/enemy-roster.md", "# Enemy roster\n\nGoblins telegraph every swing.\n")
	status := gitOut(t, repo, "status", "--porcelain")
	text, found := must[DocsFindOut](t)(f.svc.DocsFind(a, DocsFindIn{Query: "goblins telegraph"}))
	if len(found.Docs) != 1 || found.Docs[0].ID != "design/enemy-roster" || found.Docs[0].Path != "Docs/design/enemy-roster.md" {
		t.Fatalf("uncommitted doc: %q %+v", text, found.Docs)
	}

	// Links: a doc, a task, a missing doc; the code block is not a link.
	text, doc := must[DocShowOut](t)(f.svc.DocsShow(a, DocsShowIn{Doc: "design/pillars"}))
	if doc.Title != "Combat pillars" || strings.Join(doc.Unresolved, ",") != "missing-doc" || len(doc.Links) != 2 ||
		doc.Links[0].Doc != "design/enemy-roster" || doc.Links[1].Task != task || doc.Parent != "README" {
		t.Fatalf("pillars: %q %+v", text, doc)
	}
	if !strings.Contains(text, "broken links: missing-doc") {
		t.Errorf("reply does not name the broken link:\n%s", text)
	}
	_, roster := must[DocShowOut](t)(f.svc.DocsShow(a, DocsShowIn{Doc: "enemy-roster"})) // a unique file name is enough
	if strings.Join(roster.Backlinks, ",") != "design/pillars" {
		t.Errorf("backlinks of enemy-roster = %v", roster.Backlinks)
	}
	_, readme := must[DocShowOut](t)(f.svc.DocsShow(a, DocsShowIn{Doc: "README"}))
	if strings.Join(readme.Children, ",") != "design/enemy-roster,design/pillars" || len(readme.Links) != 1 || readme.Links[0].Doc != "design/pillars" {
		t.Errorf("README: children %v links %+v", readme.Children, readme.Links)
	}
	if want := "https://github.com/acme/rpg/edit/" + kb.Branch(repo) + "/Docs/design/pillars.md"; doc.EditURL != want {
		t.Errorf("edit url = %q, want %q", doc.EditURL, want)
	}
	text, _ = must[TaskDetail](t)(f.svc.Show(a, ShowIn{ID: task}))
	if !strings.Contains(text, "design/pillars: Combat pillars (Docs/design/pillars.md)") {
		t.Errorf("task_show does not list the doc:\n%s", text)
	}
	for q, want := range map[string]string{"tag:combat": "design/pillars", "links:" + task: "design/pillars", "unresolved:yes": "design/pillars",
		"under:design links:enemy-roster": "design/pillars", "": "README,design/enemy-roster,design/pillars"} {
		_, got := must[DocsFindOut](t)(f.svc.DocsFind(a, DocsFindIn{Query: q}))
		var ids []string
		for _, d := range got.Docs {
			ids = append(ids, d.ID)
		}
		if strings.Join(ids, ",") != want {
			t.Errorf("docs_find %q = %v, want %s", q, ids, want)
		}
	}

	// An edit on disk is seen by the next read.
	writeFile(t, repo, "Docs/design/enemy-roster.md", "# Enemy roster\n\nOrcs charge in pairs.\n")
	if _, got := must[DocsFindOut](t)(f.svc.DocsFind(a, DocsFindIn{Query: "orcs charge"})); len(got.Docs) != 1 {
		t.Errorf("edited doc not found: %+v", got.Docs)
	}
	writeFile(t, repo, "Docs/design/enemy-roster.md", "# Enemy roster\n\nGoblins telegraph every swing.\n")

	// A second working copy on another branch sees its own docs.
	clone := t.TempDir()
	gitOut(t, clone, "clone", "-q", repo, ".")
	gitOut(t, clone, "remote", "set-url", "origin", "https://github.com/acme/rpg.git")
	gitOut(t, clone, "checkout", "-q", "-b", "level-docs")
	writeFile(t, clone, "Docs/level/authoring.md", "# Level authoring\n\nBlockout first.\n")
	b := Caller{ID: "codex:bbbb", Cwd: clone}
	if _, got := must[DocsFindOut](t)(f.svc.DocsFind(b, DocsFindIn{Query: "blockout"})); len(got.Docs) != 1 || got.Docs[0].ID != "level/authoring" {
		t.Errorf("clone's own doc: %+v", got.Docs)
	}
	if _, got := must[DocsFindOut](t)(f.svc.DocsFind(a, DocsFindIn{Query: "blockout"})); len(got.Docs) != 0 {
		t.Errorf("first copy sees the clone's doc: %+v", got.Docs)
	}
	if _, got := must[DocsFindOut](t)(f.svc.DocsFind(b, DocsFindIn{Query: "goblins"})); len(got.Docs) != 0 {
		t.Errorf("clone sees the first copy's uncommitted doc: %+v", got.Docs)
	}

	// Nothing was written to the working copy.
	if got := gitOut(t, repo, "status", "--porcelain"); got != status {
		t.Errorf("working copy changed: %q, was %q", got, status)
	}

	// The web UI (no caller folder) reads the project's working folder: the pinned one.
	f.svc.SetWorkdir("rpg", clone)
	if _, got := must[DocsFindOut](t)(f.svc.DocsFind(Caller{}, DocsFindIn{Project: "rpg", Query: "blockout"})); len(got.Docs) != 1 {
		t.Errorf("web UI through the working folder: %+v", got.Docs)
	}
}

func TestDocsWithoutWorkingCopy(t *testing.T) {
	f := newFixture(t)
	setDocs(t, f.p, "Docs")
	if _, _, err := f.svc.DocsFind(Caller{}, DocsFindIn{Project: "rpg"}); err == nil || !strings.Contains(err.Error(), "working folder") {
		t.Errorf("no working copy: %v", err)
	}
}

func TestDocsFolderMustStayInRepo(t *testing.T) {
	f := newFixture(t)
	repo, _ := gitRepo(t, f)
	for _, bad := range []string{"../elsewhere", "C:/Docs", "/etc"} {
		setDocs(t, f.p, bad)
		if _, _, err := f.svc.DocsFind(Caller{Cwd: repo}, DocsFindIn{}); err == nil || !strings.Contains(err.Error(), "inside the repository") {
			t.Errorf("docs = %q: %v", bad, err)
		}
	}
}
