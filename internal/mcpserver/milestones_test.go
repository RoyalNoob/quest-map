package mcpserver

import (
	"strings"
	"testing"

	"github.com/RoyalNoob/quest-map/internal/board"
)

func TestMilestoneTools(t *testing.T) {
	f := newFixture(t)
	f.rebuild()
	a := agentCaller("aaaaaa")
	text, _ := must[MilestonesOut](t)(f.svc.MilestoneList(a, MilestoneListIn{}))
	if !strings.Contains(text, "No milestones defined") {
		t.Errorf("empty list = %q", text)
	}
	if _, _, err := f.svc.MilestoneSet(a, MilestoneSetIn{Name: "alpha", Date: "next week"}); err == nil {
		t.Error("bad date accepted")
	}
	must[MilestonesOut](t)(f.svc.MilestoneSet(a, MilestoneSetIn{Name: "alpha", Date: "2000-01-01"}))
	must[MilestonesOut](t)(f.svc.MilestoneSet(a, MilestoneSetIn{Name: "beta"}))
	f.task(&board.Task{Title: "Bridge", Milestone: "alpha"})
	f.task(&board.Task{Title: "Door", Milestone: "Alpha", Status: board.Done})
	f.rebuild()
	// Updating matches any case and keeps the order.
	text, out := must[MilestonesOut](t)(f.svc.MilestoneSet(a, MilestoneSetIn{Name: "ALPHA", Date: "2001-02-03"}))
	if !strings.HasPrefix(text, "Updated milestone ALPHA") || len(out.Milestones) != 2 {
		t.Fatalf("update = %q %+v", text, out)
	}
	if m := out.Milestones[0]; m.Date != "2001-02-03" || m.Open != 1 || m.Total != 2 || !m.Overdue {
		t.Errorf("alpha = %+v", m)
	}
	if _, _, err := f.svc.RecordRelease(a, RecordReleaseIn{ID: "b1", Target: "Win64"}); err != nil {
		t.Fatal(err)
	}
	text, out = must[MilestonesOut](t)(f.svc.MilestoneList(a, MilestoneListIn{}))
	if len(out.Releases) != 1 || !strings.Contains(text, "build b1") || !strings.Contains(text, "(overdue)") {
		t.Errorf("list = %q %+v", text, out)
	}
	text, out = must[MilestonesOut](t)(f.svc.MilestoneSet(a, MilestoneSetIn{Name: "beta", Remove: true}))
	if len(out.Milestones) != 1 || f.p.Config().Milestones[0].Name != "ALPHA" {
		t.Errorf("remove = %q %+v", text, out)
	}
	if _, _, err := f.svc.MilestoneSet(a, MilestoneSetIn{Name: "beta", Remove: true}); err == nil {
		t.Error("removed a missing milestone")
	}
}
