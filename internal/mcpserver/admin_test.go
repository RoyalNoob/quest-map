package mcpserver

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/RoyalNoob/quest-map/internal/board"
)

func TestProjectRename(t *testing.T) {
	f := newFixture(t)
	f.task(&board.Task{Title: "Open one"})
	f.rebuild()
	a := agentCaller("aaaaaa")
	text, out := must[ProjectOut](t)(f.svc.ProjectRename(a, ProjectRenameIn{Project: "rpg", Name: " Dragon Quest Map "}))
	if out.Name != "Dragon Quest Map" || out.Open != 1 || out.Key != "RPG" || f.p.Config().Name != "Dragon Quest Map" || !strings.Contains(text, `to "Dragon Quest Map"`) {
		t.Errorf("rename = %q %+v", text, out)
	}
	if _, _, err := f.svc.ProjectRename(a, ProjectRenameIn{Project: "rpg", Name: "two\nlines"}); err == nil {
		t.Error("multi-line name accepted")
	}
}

func TestAttach(t *testing.T) {
	f := newFixture(t)
	a := agentCaller("aaaaaa")
	b64 := base64.StdEncoding.EncodeToString([]byte("boom"))
	person := f.task(&board.Task{Title: "Decide", Doer: board.Person})
	text, _ := must[TaskReply](t)(f.svc.Attach(a, AttachIn{ID: person, Name: "crash.log", ContentB64: b64, Note: "stack trace"}))
	tk, _ := f.p.Get(person)
	last := tk.Log[len(tk.Log)-1].Text
	if want := "Attached [crash.log](../attachments/" + person + "/crash.log): stack trace"; last != want {
		t.Errorf("log = %q, want %q (reply %q)", last, want, text)
	}
	if data, err := os.ReadFile(filepath.Join(f.p.Dir(), "attachments", person, "crash.log")); string(data) != "boom" {
		t.Errorf("file = %q %v", data, err)
	}
	// A second file of the same name is kept apart.
	must[TaskReply](t)(f.svc.Attach(a, AttachIn{ID: person, Name: "crash.log", ContentB64: b64}))
	if tk, _ = f.p.Get(person); !strings.Contains(tk.Log[len(tk.Log)-1].Text, "crash-1.log") {
		t.Errorf("second = %q", tk.Log[len(tk.Log)-1].Text)
	}
	done := f.task(&board.Task{Title: "Shipped", Doer: board.Agent, Status: board.Done})
	if _, _, err := f.svc.Attach(a, AttachIn{ID: done, Name: "x.txt", ContentB64: b64}); err == nil {
		t.Error("attached to a done task")
	}
	if _, err := os.Stat(filepath.Join(f.p.Dir(), "attachments", done)); err == nil {
		t.Error("refused file was saved")
	}
	if _, _, err := f.svc.Attach(a, AttachIn{ID: person, Name: "x.txt", ContentB64: "!!"}); err == nil {
		t.Error("bad base64 accepted")
	}
}
