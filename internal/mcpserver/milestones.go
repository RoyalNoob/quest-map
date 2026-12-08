package mcpserver

import (
	"fmt"
	"slices"
	"strings"

	"github.com/RoyalNoob/quest-map/internal/board"
	"github.com/RoyalNoob/quest-map/internal/filter"
	"github.com/RoyalNoob/quest-map/internal/index"
	"github.com/pelletier/go-toml/v2"
)

// ---- milestone_set ----

// MilestoneSetIn is the input of milestone_set.
type MilestoneSetIn struct {
	Project string `json:"project,omitempty" jsonschema:"project folder or key; default: the project linked to your working folder"`
	Name    string `json:"name" jsonschema:"milestone name, e.g. alpha or vertical-slice; an existing one (any case) is updated"`
	Date    string `json:"date,omitempty" jsonschema:"target date YYYY-MM-DD; empty for no date"`
	Remove  bool   `json:"remove,omitempty" jsonschema:"remove the milestone from the project; tasks keep their milestone field"`
}

// MilestonesOut lists a project's milestones and releases.
type MilestonesOut struct {
	Project    string          `json:"project"`
	Milestones []MilestoneOut  `json:"milestones"`
	Releases   []board.Release `json:"releases,omitempty"`
}

// MilestoneOut is one defined milestone with its open and total (not archived) task counts.
type MilestoneOut struct {
	Name    string `json:"name"`
	Date    string `json:"date,omitempty"`
	Overdue bool   `json:"overdue,omitempty"`
	Open    int    `json:"open"`
	Total   int    `json:"total"`
}

// MilestoneSet adds, updates or removes one milestone in project.toml.
func (s *Service) MilestoneSet(c Caller, in MilestoneSetIn) (string, MilestonesOut, error) {
	p, err := s.project(c, in.Project)
	if err != nil {
		return "", MilestonesOut{}, err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return "", MilestonesOut{}, errorf("a milestone needs a name")
	}
	m := board.Milestone{Name: name}
	if in.Date != "" && !in.Remove {
		var d toml.LocalDate
		if err := d.UnmarshalText([]byte(in.Date)); err != nil {
			return "", MilestonesOut{}, errorf("date %q is not YYYY-MM-DD", in.Date)
		}
		m.Date = &d
	}
	ms := p.Config().Milestones
	i := slices.IndexFunc(ms, func(x board.Milestone) bool { return strings.EqualFold(x.Name, name) })
	var verb string
	switch {
	case in.Remove && i < 0:
		return "", MilestonesOut{}, errorf("%s has no milestone %q", p.Slug(), name)
	case in.Remove:
		ms, verb = slices.Delete(ms, i, i+1), "Removed"
	case i < 0:
		ms, verb = append(ms, m), "Added"
	default:
		ms[i], verb = m, "Updated"
	}
	if err := p.SetMilestones(ms); err != nil {
		return "", MilestonesOut{}, err
	}
	s.ix.RefreshProject(p.Slug())
	text, out, err := s.milestones(p, false)
	return fmt.Sprintf("%s milestone %s in %s.\n%s", verb, name, p.Slug(), text), out, err
}

// ---- milestone_list ----

// MilestoneListIn is the input of milestone_list.
type MilestoneListIn struct {
	Project string `json:"project,omitempty" jsonschema:"project folder or key; default: the project linked to your working folder"`
}

// MilestoneList lists the project's milestones with dates and task counts, and its releases.
func (s *Service) MilestoneList(c Caller, in MilestoneListIn) (string, MilestonesOut, error) {
	p, err := s.project(c, in.Project)
	if err != nil {
		return "", MilestonesOut{}, err
	}
	return s.milestones(p, true)
}

func (s *Service) milestones(p *board.Project, releases bool) (string, MilestonesOut, error) {
	out := MilestonesOut{Project: p.Slug(), Milestones: []MilestoneOut{}}
	rows, err := s.ix.Find(filter.Query{}, index.FindOptions{Project: p.Slug()})
	if err != nil {
		return "", out, err
	}
	today := s.b.Now().In(s.b.Location()).Format("2006-01-02") // dates are days in the board's time zone
	var lines []string
	for _, m := range p.Config().Milestones {
		mo := MilestoneOut{Name: m.Name}
		if m.Date != nil {
			mo.Date = m.Date.String()
		}
		for _, r := range rows {
			if strings.EqualFold(r.Milestone, m.Name) {
				mo.Total++
				if r.Status != string(board.Done) {
					mo.Open++
				}
			}
		}
		mo.Overdue = mo.Date != "" && mo.Date < today && mo.Open > 0
		out.Milestones = append(out.Milestones, mo)
		line := fmt.Sprintf("%s: %d open of %d", mo.Name, mo.Open, mo.Total)
		if mo.Date != "" {
			line += ", due " + mo.Date
		}
		if mo.Overdue {
			line += " (overdue)"
		}
		lines = append(lines, line)
	}
	if len(lines) == 0 {
		lines = append(lines, "No milestones defined in "+p.Slug()+"; add one with milestone_set.")
	}
	if releases {
		rels, err := p.Releases()
		if err != nil {
			return "", out, err
		}
		out.Releases = rels
		st, _ := s.suiteFor(p)
		if len(rels) == 0 {
			lines = append(lines, "No "+st.Words.Releases+" recorded.")
		}
		for _, r := range rels {
			line := fmt.Sprintf("%s %s, %s", st.Words.Release, r.ID, r.Date.In(s.b.Location()).Format("2006-01-02"))
			if r.Target != "" {
				line += ", " + r.Target
			}
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, "\n"), out, nil
}
