package index

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/RoyalNoob/quest-map/internal/docs"
)

// Project docs (spec §4.6): the index keeps each docs folder it was asked about – one per working copy – in
// docs and docs_fts (trigram, like kb_fts). A read walks the folder and re-reads only the files whose size or
// modification time changed, so the files on disk are always the truth, uncommitted edits included, and no
// watcher is needed. Nothing here is written anywhere but the index.

const docsSchema = `
CREATE TABLE docs (id INTEGER PRIMARY KEY, folder TEXT NOT NULL, doc TEXT NOT NULL, title TEXT, tags TEXT, links TEXT,
  mtime INTEGER, size INTEGER, UNIQUE (folder, doc));
CREATE VIRTUAL TABLE docs_fts USING fts5(title, tags, body, tokenize='trigram');
`

// DocsScan is a docs folder as the last read found it.
type DocsScan struct {
	Entries []docs.Entry
	Skipped []string // files over docs.MaxSize, by id
}

// SyncDocs brings the index up to date with the docs folder (an absolute path) and returns its docs. Hidden
// files and folders are left out, symlinks are not followed, files over docs.MaxSize are skipped.
func (ix *Index) SyncDocs(folder string) (DocsScan, error) {
	ix.docsMu.Lock()
	defer ix.docsMu.Unlock()
	type stat struct {
		mtime, size int64
		path        string
	}
	found := map[string]stat{}
	var scan DocsScan
	err := filepath.WalkDir(folder, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if p == folder {
				return err
			}
			return nil // an unreadable sub-folder is left out
		}
		if p != folder && strings.HasPrefix(d.Name(), ".") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() || d.Type()&fs.ModeSymlink != 0 || !d.Type().IsRegular() || !strings.EqualFold(filepath.Ext(p), ".md") {
			return nil
		}
		rel, err := filepath.Rel(folder, p)
		if err != nil {
			return nil
		}
		id := filepath.ToSlash(rel)
		id = id[:len(id)-len(".md")]
		fi, err := d.Info()
		if err != nil {
			return nil
		}
		if fi.Size() > docs.MaxSize {
			scan.Skipped = append(scan.Skipped, id)
			return nil
		}
		found[id] = stat{fi.ModTime().UnixNano(), fi.Size(), p}
		return nil
	})
	if err != nil {
		return scan, err
	}
	tx, err := ix.db.Begin()
	if err != nil {
		return scan, err
	}
	defer tx.Rollback()
	known := map[string]stat{}
	rows, err := tx.Query(`SELECT doc, mtime, size FROM docs WHERE folder = ?`, folder)
	if err != nil {
		return scan, err
	}
	for rows.Next() {
		var id string
		var st stat
		if err := rows.Scan(&id, &st.mtime, &st.size); err != nil {
			rows.Close()
			return scan, err
		}
		known[id] = st
	}
	rows.Close()
	drop := func(id string) error {
		if _, err := tx.Exec(`DELETE FROM docs_fts WHERE rowid = (SELECT id FROM docs WHERE folder = ? AND doc = ?)`, folder, id); err != nil {
			return err
		}
		_, err := tx.Exec(`DELETE FROM docs WHERE folder = ? AND doc = ?`, folder, id)
		return err
	}
	for id := range known {
		if _, ok := found[id]; !ok {
			if err := drop(id); err != nil {
				return scan, err
			}
		}
	}
	for id, st := range found {
		if k, ok := known[id]; ok && k.mtime == st.mtime && k.size == st.size {
			continue
		}
		data, err := os.ReadFile(st.path)
		if err != nil {
			continue // gone or locked since the walk; the next read tries again
		}
		if err := drop(id); err != nil {
			return scan, err
		}
		d := docs.Parse(id, data)
		tags, _ := json.Marshal(d.Tags)
		links, _ := json.Marshal(d.Links)
		res, err := tx.Exec(`INSERT INTO docs (folder, doc, title, tags, links, mtime, size) VALUES (?,?,?,?,?,?,?)`,
			folder, id, d.Title, string(tags), string(links), st.mtime, st.size)
		if err != nil {
			return scan, err
		}
		rowid, _ := res.LastInsertId()
		if _, err := tx.Exec(`INSERT INTO docs_fts (rowid, title, tags, body) VALUES (?,?,?,?)`, rowid, d.Title, strings.Join(d.Tags, " "), d.Body); err != nil {
			return scan, err
		}
	}
	if err := tx.Commit(); err != nil {
		return scan, err
	}
	all, err := ix.db.Query(`SELECT doc, IFNULL(title,''), IFNULL(tags,'[]'), IFNULL(links,'[]') FROM docs WHERE folder = ? ORDER BY doc`, folder)
	if err != nil {
		return scan, err
	}
	defer all.Close()
	for all.Next() {
		var e docs.Entry
		var tags, links string
		if err := all.Scan(&e.ID, &e.Title, &tags, &links); err != nil {
			return scan, err
		}
		json.Unmarshal([]byte(tags), &e.Tags)
		json.Unmarshal([]byte(links), &e.Links)
		scan.Entries = append(scan.Entries, e)
	}
	return scan, all.Err()
}

// SearchDocs ranks the docs of a folder (synced first with SyncDocs) by free words, best first: title before
// tags before body. Words too short or too common to search for give nil.
func (ix *Index) SearchDocs(folder string, words []string) ([]string, error) {
	terms := searchTerms(words)
	if len(terms) == 0 {
		return nil, nil
	}
	rows, err := ix.db.Query(`SELECT d.doc FROM docs d JOIN docs_fts f ON f.rowid = d.id
		WHERE d.folder = ? AND docs_fts MATCH ? ORDER BY bm25(docs_fts, 5.0, 3.0, 1.0)`, folder, strings.Join(terms, " OR "))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}
