package server

import (
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/RoyalNoob/quest-map/internal/mcpserver"
	"github.com/RoyalNoob/quest-map/internal/vcs"
)

// REST for project docs (§4.6), read-only: the web UI reads the docs folder in the project's working folder
// through the same code as docs_find / docs_show (an empty Caller), and hands editing to the person's editor
// or git host. quest-map never writes docs.

func (s *Server) docsRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/docs/{project}", s.api(s.apiDocsFind))
	mux.HandleFunc("PUT /api/projects/{project}/docs", s.api(s.apiSetDocs))
	mux.HandleFunc("GET /api/docs/{project}/show", s.api(s.apiDocsShow))
	mux.HandleFunc("GET /api/docs/{project}/graph", s.api(s.apiDocsGraph))
	mux.HandleFunc("POST /api/docs/{project}/open", s.api(s.apiDocsOpen))
	mux.HandleFunc("GET /api/docs/{project}/files/{path...}", s.serveDocsFile)
	mux.HandleFunc("GET /api/tasks/{id}/docs", s.api(s.apiTaskDocs))
}

// apiSetDocs sets the project's docs folder from Settings ("" turns docs off).
func (s *Server) apiSetDocs(r *http.Request) (any, error) {
	p, err := s.projectArg(r.PathValue("project"))
	if err != nil {
		return nil, err
	}
	var in struct {
		Docs string `json:"docs"`
	}
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	if err := p.SetDocs(in.Docs); err != nil {
		return nil, badRequest("%v", err)
	}
	return nil, s.Index.RefreshProject(p.Slug())
}

func (s *Server) apiDocsFind(r *http.Request) (any, error) {
	_, out, err := s.MCP.DocsFind(mcpserver.Caller{}, mcpserver.DocsFindIn{Query: r.URL.Query().Get("q"), Project: r.PathValue("project")})
	return out, err
}

func (s *Server) apiDocsShow(r *http.Request) (any, error) {
	_, out, err := s.MCP.DocsShow(mcpserver.Caller{}, mcpserver.DocsShowIn{Doc: r.URL.Query().Get("doc"), Project: r.PathValue("project")})
	return out, err
}

// openFile opens a file with the OS default app for it, without a shell. Tests replace it.
var openFile = func(path string) error {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", path)
	} else {
		cmd = exec.Command("xdg-open", path)
	}
	vcs.HideWindow(cmd)
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}

// isLoopback says whether a request comes from this machine: only then is opening a file here what the person
// asked for.
func isLoopback(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// apiDocsOpen opens a doc of the project's working folder in the OS default app for .md files.
func (s *Server) apiDocsOpen(r *http.Request) (any, error) {
	if !isLoopback(r) {
		return nil, apiError{http.StatusForbidden, "Open in editor works only on the machine quest-map runs on"}
	}
	_, out, err := s.MCP.DocsShow(mcpserver.Caller{}, mcpserver.DocsShowIn{Doc: r.URL.Query().Get("doc"), Project: r.PathValue("project")})
	if err != nil {
		return nil, err
	}
	// out.File comes from the docs folder walk (a .md file, no symlink); check again that it is still one.
	if fi, err := os.Lstat(out.File); err != nil || !fi.Mode().IsRegular() || !strings.EqualFold(filepath.Ext(out.File), ".md") {
		return nil, badRequest("%s is not a doc file", out.Path)
	}
	return nil, openFile(out.File)
}

// docImageTypes are the files a doc may show: images, sniffed like plugin blobs.
var docImageTypes = map[string]bool{"image/png": true, "image/jpeg": true, "image/gif": true, "image/webp": true}

// serveDocsFile serves an image inside the docs folder (what a doc links with ![..](shot.png)); nothing else.
func (s *Server) serveDocsFile(w http.ResponseWriter, r *http.Request) {
	fail := func(err error) { s.api(func(*http.Request) (any, error) { return nil, err })(w, r) }
	p, err := s.projectArg(r.PathValue("project"))
	if err != nil {
		fail(err)
		return
	}
	place, err := s.MCP.DocsFolder(mcpserver.Caller{}, p)
	if err != nil {
		fail(err)
		return
	}
	file, err := insideFolder(place.Folder, r.PathValue("path"))
	if err != nil {
		fail(err)
		return
	}
	data, err := os.ReadFile(file)
	if err != nil || len(data) > 10<<20 {
		fail(apiError{http.StatusNotFound, "no such image in the docs folder"})
		return
	}
	ct := http.DetectContentType(data)
	if !docImageTypes[ct] {
		fail(apiError{http.StatusUnsupportedMediaType, "only PNG, JPEG, GIF and WebP images are served from the docs folder"})
		return
	}
	h := w.Header()
	h.Set("Content-Type", ct)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	w.Write(data)
}

// insideFolder joins a slash path to folder and refuses one that leaves it: "..", an absolute path, a hidden
// part, or a symlink anywhere on the way.
func insideFolder(folder, rel string) (string, error) {
	notFound := apiError{http.StatusNotFound, "no such file in the docs folder"}
	if rel == "" || strings.Contains(rel, "\\") || strings.Contains(rel, ":") {
		return "", notFound
	}
	cur := folder
	for _, part := range strings.Split(rel, "/") {
		if part == "" || part == "." || part == ".." || strings.HasPrefix(part, ".") {
			return "", notFound
		}
		cur = filepath.Join(cur, part)
		fi, err := os.Lstat(cur)
		if err != nil || fi.Mode()&os.ModeSymlink != 0 {
			return "", notFound
		}
	}
	if fi, err := os.Lstat(cur); err != nil || !fi.Mode().IsRegular() {
		return "", notFound
	}
	return cur, nil
}

// apiTaskDocs lists the docs that link to a task (the task drawer's Docs section).
func (s *Server) apiTaskDocs(r *http.Request) (any, error) {
	p, id, err := s.projectOfID(r.PathValue("id"))
	if err != nil {
		return nil, err
	}
	out := s.MCP.DocsForTask(mcpserver.Caller{}, p, id)
	if out == nil {
		out = []mcpserver.DocOut{}
	}
	return out, nil
}

// apiDocsGraph is the docs graph (§4.8): ?doc=<id>&depth=1|2 for a doc's neighbourhood, else the folder
// ?under=<folder> with orphans=yes and tasks=no.
func (s *Server) apiDocsGraph(r *http.Request) (any, error) {
	q := r.URL.Query()
	depth := 1
	if q.Get("depth") == "2" {
		depth = 2
	}
	return s.MCP.DocsGraph(mcpserver.Caller{}, mcpserver.DocsGraphIn{Project: r.PathValue("project"), Doc: q.Get("doc"), Depth: depth,
		Under: q.Get("under"), Orphans: q.Get("orphans") == "yes", NoTasks: q.Get("tasks") == "no"})
}
