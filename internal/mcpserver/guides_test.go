package mcpserver

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/RoyalNoob/quest-map/internal/board"
	"github.com/RoyalNoob/quest-map/internal/kb"
)

// setGuides replaces the [kb] guides of the project's project.toml with toml.
func setGuides(t *testing.T, p *board.Project, toml string) {
	t.Helper()
	path := filepath.Join(p.Dir(), "project.toml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	data = regexp.MustCompile(`(?s)\n\[\[kb\.guides\]\].*`).ReplaceAll(data, nil)
	if err := os.WriteFile(path, append(data, []byte("\n"+toml)...), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := p.ReloadConfig(); err != nil {
		t.Fatal(err)
	}
}

const setupGuide = `[[kb.guides]]
title = "Dev environment setup"
question = "How do I set up a dev machine for this project?"
from = ["Docs/setup/**", "README.md"]
notes = "Windows first."

[[kb.guides]]
title = "Level authoring"
from = ["Docs/level"]
refresh = "manual"
`

// TestGuidesDoneWhen is the M13 acceptance check (§11): refresh tasks for missing and stale guides (one open per
// guide), the coverage check on kb_write, docs added under from, manual guides, ranking, and a guide removed
// from the config.
func TestGuidesDoneWhen(t *testing.T) {
	f := newFixture(t)
	repo, commit := gitRepo(t, f)
	commit("README.md", "# RPG\n", "readme")
	commit("Docs/setup/tools.md", "Install the engine 5.4 and VS 2022.\n", "setup")
	commit("Docs/setup/sdk.md", "Install the console SDK.\n", "sdk")
	commit("Docs/level/blockout.md", "Blockout first.\n", "level")
	setGuides(t, f.p, setupGuide)
	if err := f.svc.SetWorkdir("rpg", repo); err != nil {
		t.Fatal(err)
	}
	a := Caller{ID: "claude-code:aaaa", Cwd: repo}
	closeTask := func(id string) {
		t.Helper()
		done := board.Done
		if _, err := f.p.Update(id, me, board.Edit{Status: &done}, "", nil); err != nil {
			t.Fatal(err)
		}
		f.rebuild()
	}

	// A configured guide with no page gets one refresh task; the manual one gets none; a second sweep adds none.
	created, err := f.svc.RefreshGuides(f.p, "")
	if err != nil || len(created) != 1 {
		t.Fatalf("first sweep = %v %v", created, err)
	}
	task, _ := f.p.Get(created[0])
	if task.Title != "Refresh guide: Dev environment setup" || task.Custom["guide"] != "dev-environment-setup" || task.Doer != board.Agent ||
		!strings.Contains(task.Body, "`Docs/setup/tools.md`") || !strings.Contains(task.Body, `guide: "dev-environment-setup"`) || !strings.Contains(task.Body, "Windows first.") {
		t.Errorf("refresh task = %+v", task)
	}
	if again, _ := f.svc.RefreshGuides(f.p, ""); len(again) != 0 {
		t.Errorf("second sweep = %v", again)
	}

	// kb_write with sources that leave out a matched file is refused naming it; without sources it is fresh.
	_, _, err = f.svc.KBWrite(a, KBWriteIn{Guide: "dev-environment-setup", Body: "Install the engine.", Sources: []string{"Docs/setup/tools.md", "README.md"}})
	if err == nil || !strings.Contains(err.Error(), "Docs/setup/sdk.md") {
		t.Fatalf("incomplete sources: %v", err)
	}
	text, page := must[PageOut](t)(f.svc.KBWrite(a, KBWriteIn{Guide: "dev-environment-setup", Body: "Install the engine 5.4, VS 2022 and the console SDK."}))
	if page.Ref != "rpg/dev-environment-setup" || page.Guide != "dev-environment-setup" || page.Freshness.Status != kb.Fresh ||
		page.Title != "Dev environment setup" || len(page.Sources) != 3 {
		t.Fatalf("guide write = %q %+v", text, page)
	}
	closeTask(created[0])

	// An ordinary answer about the same words ranks below the guide.
	must[PageOut](t)(f.svc.KBWrite(a, KBWriteIn{Project: "rpg", Title: "Dev machine crash on setup", Question: "Why does a dev machine crash during setup?", Body: "Old GPU driver."}))
	_, found := must[KBFindOut](t)(f.svc.KBFind(a, KBFindIn{Query: "how do I set up a dev machine"}))
	if len(found.Pages) < 2 || found.Pages[0].Ref != "rpg/dev-environment-setup" {
		t.Errorf("guide not first: %+v", found.Pages)
	}
	if _, g := must[KBFindOut](t)(f.svc.KBFind(a, KBFindIn{Query: "guide:yes"})); len(g.Pages) != 1 {
		t.Errorf("guide:yes = %+v", g.Pages)
	}

	// Editing a matched doc makes the guide stale and opens exactly one new task; a second edit adds none.
	commit("Docs/setup/tools.md", "Install the engine 5.5 and VS 2022.\n", "engine bump")
	created, _ = f.svc.RefreshGuides(f.p, "")
	commit("Docs/setup/tools.md", "Install the engine 5.5 and VS 2026.\n", "vs bump")
	again, _ := f.svc.RefreshGuides(f.p, "")
	if len(created) != 1 || len(again) != 0 {
		t.Fatalf("after editing a doc: %v then %v", created, again)
	}
	if task, _ := f.p.Get(created[0]); !strings.Contains(task.Body, "is stale") || !strings.Contains(task.Body, "`Docs/setup/tools.md`") {
		t.Errorf("stale task body:\n%s", task.Body)
	}
	must[PageOut](t)(f.svc.KBWrite(a, KBWriteIn{Guide: "dev-environment-setup", Body: "Install the engine 5.5, VS 2026 and the console SDK."}))
	closeTask(created[0])

	// A doc added under from makes it stale too (not committed yet), named as new.
	os.WriteFile(filepath.Join(repo, "Docs", "setup", "perforce.md"), []byte("Map the depot.\n"), 0o644)
	_, shown := must[PageOut](t)(f.svc.KBShow(a, KBShowIn{Page: "dev-environment-setup"}))
	if shown.Freshness.Status != kb.Stale || strings.Join(shown.Freshness.Changed, ",") != "Docs/setup/perforce.md"+NewSuffix {
		t.Errorf("added doc: %+v", shown.Freshness)
	}
	if created, _ = f.svc.RefreshGuides(f.p, ""); len(created) != 1 {
		t.Errorf("added doc opened %v", created)
	}

	// The manual guide gets a task only on request ("Make refresh task"), and only once.
	states := f.svc.Guides(Caller{}, f.p)
	if len(states) != 2 || states[1].State != "missing" || !states[1].Manual || states[1].Task != "" || strings.Join(states[1].Files, ",") != "Docs/level/blockout.md" {
		t.Fatalf("manual guide state = %+v", states)
	}
	if m, err := f.svc.RefreshGuides(f.p, "level-authoring"); err != nil || len(m) != 1 {
		t.Errorf("make refresh task = %v %v", m, err)
	}
	if _, err := f.svc.RefreshGuides(f.p, "level-authoring"); err == nil || !strings.Contains(err.Error(), "already has an open refresh task") {
		t.Errorf("second make refresh task: %v", err)
	}

	// A guide removed from the config stays as an answer and gets no more tasks.
	setGuides(t, f.p, "")
	commit("Docs/setup/tools.md", "Install the engine 5.6.\n", "engine bump again")
	if c, _ := f.svc.RefreshGuides(f.p, ""); len(c) != 0 {
		t.Errorf("removed guide opened %v", c)
	}
	_, found = must[KBFindOut](t)(f.svc.KBFind(a, KBFindIn{Query: "dev environment setup"}))
	kept := false
	for _, pg := range found.Pages {
		kept = kept || pg.Ref == "rpg/dev-environment-setup"
	}
	if !kept {
		t.Errorf("removed guide's page is gone: %+v", found.Pages)
	}
	if _, _, err := f.svc.KBWrite(a, KBWriteIn{Guide: "dev-environment-setup", Body: "x"}); err == nil || !strings.Contains(err.Error(), "no guide") {
		t.Errorf("kb_write for a removed guide: %v", err)
	}
}

func TestMatchFrom(t *testing.T) {
	root := t.TempDir()
	for _, f := range []string{"Docs/a.md", "Docs/sub/b.md", "Docs/sub/deep/c.txt", "Docs/.hidden/x.md", "README.md", "Content/big.uasset"} {
		os.MkdirAll(filepath.Join(root, filepath.Dir(f)), 0o755)
		os.WriteFile(filepath.Join(root, f), []byte("x"), 0o644)
	}
	for pat, want := range map[string]string{
		"Docs/**/*.md": "Docs/a.md,Docs/sub/b.md", "Docs": "Docs/a.md,Docs/sub/b.md,Docs/sub/deep/c.txt", "README.md": "README.md",
		"Docs/*.MD": "Docs/a.md", "Docs/sub/*": "Docs/sub/b.md",
	} {
		got, err := kb.MatchFrom(root, []string{pat})
		if err != nil || strings.Join(got, ",") != want {
			t.Errorf("%s = %v %v, want %s", pat, got, err, want)
		}
	}
	for _, bad := range []string{"../x", "/etc", "C:/x", "Nope/**"} {
		if _, err := kb.MatchFrom(root, []string{bad}); err == nil {
			t.Errorf("%s allowed", bad)
		}
	}
}
