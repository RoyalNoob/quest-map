package mcpserver

import (
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/RoyalNoob/quest-map/internal/board"
	"github.com/RoyalNoob/quest-map/internal/filter"
	"github.com/RoyalNoob/quest-map/internal/index"
)

// ---- project_rename ----

// ProjectRenameIn is the input of project_rename.
type ProjectRenameIn struct {
	Project string `json:"project,omitempty" jsonschema:"project folder or key; default: the project linked to your working folder"`
	Name    string `json:"name" jsonschema:"new display name; the key, folder and task ids stay the same"`
}

// ProjectRename changes a project's display name.
func (s *Service) ProjectRename(c Caller, in ProjectRenameIn) (string, ProjectOut, error) {
	p, err := s.project(c, in.Project)
	if err != nil {
		return "", ProjectOut{}, err
	}
	old := p.Config().Name
	if err := p.SetName(in.Name); err != nil {
		return "", ProjectOut{}, err
	}
	s.ix.Notify(index.Change{Kind: "project", Project: p.Slug()})
	rows, err := s.ix.Find(filter.Query{Terms: []filter.Term{{Neg: true, Key: "status", Value: "done"}}}, index.FindOptions{Project: p.Slug()})
	if err != nil {
		return "", ProjectOut{}, err
	}
	cfg := p.Config()
	return fmt.Sprintf("Renamed %s (%s) from %q to %q.", p.Slug(), p.Key(), old, cfg.Name),
		ProjectOut{Slug: p.Slug(), Key: p.Key(), Name: cfg.Name, Repos: cfg.Repos, Open: len(rows)}, nil
}

// ---- task_attach ----

// AttachIn is the input of task_attach.
type AttachIn struct {
	ID         string `json:"id" jsonschema:"task id, e.g. RPG-12"`
	Name       string `json:"name" jsonschema:"file name with extension, e.g. crash.log or bridge.png"`
	ContentB64 string `json:"content_base64" jsonschema:"the file, base64-encoded, up to 10 MB"`
	Note       string `json:"note,omitempty" jsonschema:"what the file is; logged with the link"`
	UsageArgs
}

// Attach saves a file with a task and logs a link to it. It counts as a note: allowed on person tasks, not on
// done tasks or tasks another session holds.
func (s *Service) Attach(c Caller, in AttachIn) (string, TaskReply, error) {
	p, id, err := s.projectOfID(in.ID)
	if err != nil {
		return "", TaskReply{}, err
	}
	data, err := base64.StdEncoding.DecodeString(in.ContentB64)
	if err != nil {
		return "", TaskReply{}, errorf("content_base64 is not valid base64")
	}
	if len(data) == 0 {
		return "", TaskReply{}, errorf("the file is empty")
	}
	return s.write(c, p, id, in.UsageArgs, agentCheck(c, true, nil), func(by board.Actor, u *board.Usage, check func(*board.Task) error) (*board.Task, error) {
		cur, err := p.Get(id)
		if err != nil {
			return nil, err
		}
		if err := check(cur); err != nil { // checked again under the mutex by UpdateIf; this keeps refused files off disk
			return nil, err
		}
		saved, err := p.SaveAttachment(id, in.Name, data)
		if err != nil {
			return nil, err
		}
		line := fmt.Sprintf("Attached [%s](../attachments/%s/%s)", saved, id, saved)
		if n := strings.TrimSpace(in.Note); n != "" {
			line += ": " + n
		}
		return p.UpdateIf(id, by, board.Edit{}, line, u, check)
	})
}
