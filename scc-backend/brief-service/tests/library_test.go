package tests

import (
	"fmt"
	"testing"

	"scc/brief-service/brief"
	"scc/brief-service/planning"
)

// The marketer's own order: folders, moving briefs between them, deleting a brief.
func TestFoldersAndDeletingBriefs(t *testing.T) {
	srv := newServer(t)
	var a, b planning.View
	call(t, srv, "POST", "/api/briefs", `{"text":"Istanbul skincare"}`, &a)
	call(t, srv, "POST", "/api/briefs", `{"text":"Istanbul perfume"}`, &b)

	var f brief.Folder
	if code := call(t, srv, "POST", "/api/folders", `{"name":"  Winter  "}`, &f); code != 201 || f.Name != "Winter" {
		t.Fatalf("create folder: %d %+v", code, f)
	}
	if code := call(t, srv, "PUT", fmt.Sprintf("/api/briefs/%d/folder", a.Brief.ID), fmt.Sprintf(`{"folder_id":%d}`, f.ID), nil); code != 204 {
		t.Fatalf("move: %d", code)
	}
	if code := call(t, srv, "PUT", fmt.Sprintf("/api/briefs/%d/folder", a.Brief.ID), `{"folder_id":999}`, nil); code != 404 {
		t.Fatalf("move to a missing folder: %d, want 404", code)
	}
	folderOf := func() map[int64]int64 {
		var list []brief.Entry
		call(t, srv, "GET", "/api/briefs", "", &list)
		out := map[int64]int64{}
		for _, e := range list {
			out[e.ID] = e.FolderID
		}
		return out
	}
	if got := folderOf(); got[a.Brief.ID] != f.ID || got[b.Brief.ID] != 0 {
		t.Fatalf("folders %v", got)
	}

	if code := call(t, srv, "PATCH", fmt.Sprintf("/api/folders/%d", f.ID), `{"name":"Kış"}`, &f); code != 200 || f.Name != "Kış" {
		t.Fatalf("rename: %d %+v", code, f)
	}

	// Deleting a brief takes it off the list and closes it; deleting again changes nothing.
	for range 2 {
		if code := call(t, srv, "DELETE", fmt.Sprintf("/api/briefs/%d", b.Brief.ID), "", nil); code != 204 {
			t.Fatalf("delete brief: %d", code)
		}
	}
	if got := folderOf(); len(got) != 1 {
		t.Fatalf("after delete: %v", got)
	}
	if code := call(t, srv, "GET", fmt.Sprintf("/api/briefs/%d", b.Brief.ID), "", nil); code != 404 {
		t.Fatalf("a deleted brief opens: %d, want 404", code)
	}

	// Deleting a folder keeps its briefs, outside any folder.
	if code := call(t, srv, "DELETE", fmt.Sprintf("/api/folders/%d", f.ID), "", nil); code != 204 {
		t.Fatalf("delete folder: %d", code)
	}
	if got := folderOf(); got[a.Brief.ID] != 0 {
		t.Fatalf("brief left in a deleted folder: %v", got)
	}
}
