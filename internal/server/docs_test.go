package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/RoyalNoob/quest-map/internal/mcpserver"
)

// TestDocsREST is the M12 check for the web UI side (§4.6): docs come from the project's working folder, Open
// in editor opens only a doc file and only for this machine, and only images inside the docs folder are served.
func TestDocsREST(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	s, p := startWithProject(t)
	repo := t.TempDir()
	if out, err := exec.Command("git", "-C", repo, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	write := func(rel, content string) {
		path := filepath.Join(repo, filepath.FromSlash(rel))
		os.MkdirAll(filepath.Dir(path), 0o755)
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("Docs/intro.md", "# Intro\n\n![shot](img/shot.png) See [[RPG-1]] and [[gone]].\n")
	write("Docs/img/shot.png", "\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x02\x00\x00\x00")
	write("Docs/img/notes.txt", "not an image")
	write("secret.png", "\x89PNG\r\n\x1a\n")
	if err := s.MCP.SetWorkdir("rpg", repo); err != nil {
		t.Fatal(err)
	}
	br := newBrowser(t, s)

	// The docs folder is set in Settings; a path leaving the repository is refused.
	for _, bad := range []string{"../Docs", "/etc", "C:/Docs", "."} {
		if code := br.do("PUT", "/api/projects/rpg/docs", map[string]string{"docs": bad}, nil); code != 400 {
			t.Errorf("docs %q = %d, want 400", bad, code)
		}
	}
	if code := br.do("PUT", "/api/projects/rpg/docs", map[string]string{"docs": `Docs\`}, nil); code != 200 || p.Config().Docs != "Docs" {
		t.Fatalf("set docs = %d %q", code, p.Config().Docs)
	}

	var list mcpserver.DocsFindOut
	if code := br.do("GET", "/api/docs/rpg", nil, &list); code != 200 || len(list.Docs) != 1 || list.Docs[0].ID != "intro" {
		t.Fatalf("list = %d %+v", code, list)
	}
	var doc mcpserver.DocShowOut
	if code := br.do("GET", "/api/docs/rpg/show?doc=intro", nil, &doc); code != 200 || doc.Title != "Intro" ||
		strings.Join(doc.Unresolved, ",") != "gone" || len(doc.Links) != 1 || doc.Links[0].Task != "RPG-1" {
		t.Fatalf("show = %d %+v", code, doc)
	}
	var forTask []mcpserver.DocOut
	if br.do("GET", "/api/tasks/RPG-1/docs", nil, &forTask); len(forTask) != 1 || forTask[0].Path != "Docs/intro.md" {
		t.Errorf("task docs = %+v", forTask)
	}

	// Open in editor: the doc's file, from this machine only.
	var opened string
	realOpen := openFile
	openFile = func(path string) error { opened = path; return nil }
	t.Cleanup(func() { openFile = realOpen })
	if code := br.do("POST", "/api/docs/rpg/open?doc=intro", nil, nil); code != 200 || opened != filepath.Join(repo, "Docs", "intro.md") {
		t.Errorf("open = %d %q", code, opened)
	}
	if code := br.do("POST", "/api/docs/rpg/open?doc=../secret", nil, nil); code == 200 {
		t.Errorf("open outside the docs folder = %d", code)
	}
	opened = ""
	r := httptest.NewRequest("POST", "/api/docs/rpg/open?doc=intro", nil)
	r.RemoteAddr = "192.0.2.7:5000"
	r.SetPathValue("project", "rpg")
	if _, err := s.apiDocsOpen(r); err == nil || opened != "" {
		t.Errorf("open from another machine: %v, opened %q", err, opened)
	}

	// Images inside the docs folder only.
	get := func(path string) (int, string) {
		req, _ := http.NewRequest("GET", br.base+path, nil)
		req.AddCookie(br.cookie)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		io.Copy(io.Discard, resp.Body)
		return resp.StatusCode, resp.Header.Get("Content-Type")
	}
	if code, ct := get("/api/docs/rpg/files/img/shot.png"); code != 200 || ct != "image/png" {
		t.Errorf("image = %d %s", code, ct)
	}
	for _, bad := range []string{"/api/docs/rpg/files/img/notes.txt", "/api/docs/rpg/files/intro.md", "/api/docs/rpg/files/%2e%2e/secret.png",
		"/api/docs/rpg/files/..%2fsecret.png", "/api/docs/rpg/files/img%5c..%5c..%5csecret.png"} {
		if code, _ := get(bad); code == 200 {
			t.Errorf("%s = 200", bad)
		}
	}
	for _, bad := range []string{"../secret.png", "img/../../secret.png", ".git/config", "/etc/passwd", `img\..\..\secret.png`, "C:/x.png"} {
		if _, err := insideFolder(filepath.Join(repo, "Docs"), bad); err == nil {
			t.Errorf("insideFolder(%q) allowed", bad)
		}
	}

	// Guides (§4.7): the list shows a manual guide as missing; "Make refresh task" opens one task, then refuses.
	// They are written in Settings; saving returns how each stands, a from matching nothing shows as a problem.
	for _, bad := range []string{`[{"title":"x"}]`, `[{"title":"!!","from":["Docs"]}]`, `[{"title":"a","from":["../x"]}]`,
		`[{"title":"A","from":["Docs"]},{"title":"a","from":["Docs"]}]`, `[{"title":"a","from":["Docs"],"refresh":"weekly"}]`} {
		if code := br.do("PUT", "/api/guides/rpg", json.RawMessage(`{"guides":`+bad+`}`), nil); code != 400 {
			t.Errorf("guides %s = %d, want 400", bad, code)
		}
	}
	var guides []mcpserver.GuideState
	in := `{"guides":[{"title":" Intro guide ","from":["Docs/*.md"," "],"refresh":"manual"},{"title":"Art","from":["Art/**"]}]}`
	if code := br.do("PUT", "/api/guides/rpg", json.RawMessage(in), &guides); code != 200 || len(guides) != 2 || guides[0].State != "missing" ||
		!guides[0].Manual || guides[0].Task != "" || guides[1].State != "problem" || !strings.Contains(guides[1].Problem, "matches no file") {
		t.Fatalf("save guides = %d %+v", code, guides)
	}
	if err := p.ReloadConfig(); err != nil {
		t.Fatal(err)
	}
	if g := p.Config().Guides(); len(g) != 2 || g[0].Title != "Intro guide" || strings.Join(g[0].From, ",") != "Docs/*.md" || !g[0].Manual() || g[1].Manual() {
		t.Fatalf("project.toml guides = %+v", g)
	}
	var projects []projectJSON
	if br.do("GET", "/api/projects", nil, &projects); len(projects) != 2 || projects[1].Docs != "Docs" || len(projects[1].Guides) != 2 {
		t.Errorf("projects = %+v", projects)
	}
	var made map[string][]string
	if code := br.do("POST", "/api/guides/rpg/intro-guide/task", nil, &made); code != 200 || len(made["created"]) != 1 {
		t.Errorf("make refresh task = %d %+v", code, made)
	}
	if code := br.do("POST", "/api/guides/rpg/intro-guide/task", nil, nil); code != 400 {
		t.Errorf("second make refresh task = %d, want 400", code)
	}
	if br.do("GET", "/api/guides/rpg", nil, &guides); guides[0].Task != made["created"][0] {
		t.Errorf("guide does not show its task: %+v", guides[0])
	}
}
