package brief

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	pg "github.com/go-jet/jet/v2/postgres"

	"scc/brief-service/briefdb"
	t "scc/brief-service/briefdb/table"
)

// The library is the marketer's own order of briefs: folders, which folder each brief is in, and
// briefs taken off the list. None of it changes a brief: a deleted brief is kept with its plans,
// campaign and sends (D22); it only leaves the list.

var (
	ErrFolderNotFound = errors.New("folder not found")
	ErrFolderName     = errors.New("a folder name is 1-60 characters")
)

// Folder groups briefs.
type Folder struct {
	ID        int64     `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// Entry is a brief as the list shows it: with its folder (0: not in a folder).
type Entry struct {
	Brief
	FolderID int64 `json:"folder_id" db:"folder_id" doc:"0: not in a folder"`
}

var folderColumns = briefdb.Named(t.Folders.ID, t.Folders.Name, t.Folders.CreatedAt)

// Entries lists the briefs not deleted, newest first, each with its folder.
func (s *Store) Entries(ctx context.Context, limit int) ([]Entry, error) {
	b, bf, d := t.Briefs, t.BriefFolders, t.DeletedBriefs
	list, err := briefdb.All[Entry](ctx, s.db, briefdb.Select(append(slices.Clone(briefColumns), pg.COALESCE(bf.FolderID, pg.Int(0)).AS("folder_id"))).
		FROM(b.LEFT_JOIN(bf, bf.BriefID.EQ(b.ID))).
		WHERE(pg.NOT(pg.EXISTS(pg.SELECT(d.BriefID).FROM(d).WHERE(d.BriefID.EQ(b.ID))))).
		ORDER_BY(b.ID.DESC()).LIMIT(int64(limit)))
	for i := range list {
		list[i].CreatedAt = list[i].CreatedAt.UTC()
	}
	return list, err
}

// Deleted says whether a brief was taken off the list.
func (s *Store) Deleted(ctx context.Context, id int64) (bool, error) {
	var n int64
	err := briefdb.Scan(ctx, s.db, pg.SELECT(pg.COUNT(pg.STAR)).FROM(t.DeletedBriefs).WHERE(t.DeletedBriefs.BriefID.EQ(pg.Int(id))), &n)
	return n > 0, err
}

// Delete takes a brief off the list (again: nothing happens).
func (s *Store) Delete(ctx context.Context, id int64, now time.Time) error {
	if _, err := s.Get(ctx, id); err != nil {
		return err
	}
	d := t.DeletedBriefs
	_, err := briefdb.Exec(ctx, s.db, d.INSERT(d.BriefID, d.DeletedAt).VALUES(id, now.UTC()).ON_CONFLICT(d.BriefID).DO_NOTHING())
	return err
}

// Folders lists the folders by name.
func (s *Store) Folders(ctx context.Context) ([]Folder, error) {
	return briefdb.All[Folder](ctx, s.db, briefdb.Select(folderColumns).FROM(t.Folders).ORDER_BY(t.Folders.Name, t.Folders.ID))
}

func folderName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if n := len([]rune(name)); n < 1 || n > 60 {
		return "", ErrFolderName
	}
	return name, nil
}

// CreateFolder adds a folder.
func (s *Store) CreateFolder(ctx context.Context, name string, now time.Time) (Folder, error) {
	name, err := folderName(name)
	if err != nil {
		return Folder{}, err
	}
	f := t.Folders
	return briefdb.One[Folder](ctx, s.db, f.INSERT(f.Name, f.CreatedAt).VALUES(name, now.UTC()).RETURNING(folderColumns...))
}

// RenameFolder renames a folder.
func (s *Store) RenameFolder(ctx context.Context, id int64, name string) (Folder, error) {
	name, err := folderName(name)
	if err != nil {
		return Folder{}, err
	}
	f := t.Folders
	out, err := briefdb.All[Folder](ctx, s.db, f.UPDATE(f.Name).SET(name).WHERE(f.ID.EQ(pg.Int(id))).RETURNING(folderColumns...))
	if err != nil {
		return Folder{}, err
	}
	if len(out) == 0 {
		return Folder{}, ErrFolderNotFound
	}
	return out[0], nil
}

// DeleteFolder removes a folder; its briefs stay, outside any folder.
func (s *Store) DeleteFolder(ctx context.Context, id int64) error {
	n, err := briefdb.Exec(ctx, s.db, t.Folders.DELETE().WHERE(t.Folders.ID.EQ(pg.Int(id))))
	if err == nil && n == 0 {
		return ErrFolderNotFound
	}
	return err
}

// Move puts a brief in a folder; folder 0 takes it out of any folder.
func (s *Store) Move(ctx context.Context, briefID, folderID int64) error {
	if _, err := s.Get(ctx, briefID); err != nil {
		return err
	}
	bf := t.BriefFolders
	if folderID == 0 {
		_, err := briefdb.Exec(ctx, s.db, bf.DELETE().WHERE(bf.BriefID.EQ(pg.Int(briefID))))
		return err
	}
	var n int64
	if err := briefdb.Scan(ctx, s.db, pg.SELECT(pg.COUNT(pg.STAR)).FROM(t.Folders).WHERE(t.Folders.ID.EQ(pg.Int(folderID))), &n); err != nil {
		return err
	}
	if n == 0 {
		return ErrFolderNotFound
	}
	_, err := briefdb.Exec(ctx, s.db, bf.INSERT(bf.BriefID, bf.FolderID).VALUES(briefID, folderID).
		ON_CONFLICT(bf.BriefID).DO_UPDATE(pg.SET(bf.FolderID.SET(bf.EXCLUDED.FolderID))))
	return err
}
