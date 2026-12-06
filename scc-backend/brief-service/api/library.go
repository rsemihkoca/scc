package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"scc/brief-service/brief"
	"scc/brief-service/campaign"
)

// The marketer's own order of briefs: folders, moving a brief between them, deleting a brief.

type (
	folderName struct {
		Name string `json:"name" minLength:"1" maxLength:"60"`
	}
	folderInput struct{ Body folderName }
	folderID    struct {
		ID int64 `path:"id" minimum:"1"`
	}
	renameInput struct {
		ID   int64 `path:"id" minimum:"1"`
		Body folderName
	}
	moveInput struct {
		ID   int64 `path:"id" minimum:"1"`
		Body struct {
			FolderID int64 `json:"folder_id" minimum:"0" doc:"0: out of any folder"`
		}
	}
	folderOutput  struct{ Body brief.Folder }
	foldersOutput struct{ Body []brief.Folder }
)

// ErrStillSending: a brief whose campaign is sending (or paused) is stopped before it is deleted.
var ErrStillSending = errors.New("this brief's campaign is still sending: stop it first")

func registerLibrary(api huma.API, h handlers) {
	huma.Get(api, "/api/folders", h.folders, op("list-folders", "Folders, by name"))
	huma.Register(api, huma.Operation{OperationID: "create-folder", Method: http.MethodPost, Path: "/api/folders",
		Summary: "Add a folder", DefaultStatus: http.StatusCreated}, h.createFolder)
	huma.Patch(api, "/api/folders/{id}", h.renameFolder, op("rename-folder", "Rename a folder"))
	huma.Delete(api, "/api/folders/{id}", h.deleteFolder, op("delete-folder", "Remove a folder; its briefs stay, outside any folder"))
	huma.Put(api, "/api/briefs/{id}/folder", h.moveBrief, op("move-brief", "Put a brief in a folder (0: out of any folder)"))
	huma.Delete(api, "/api/briefs/{id}", h.deleteBrief, op("delete-brief", "Take a brief off the list (kept for the record, D22)"))
}

func (h handlers) folders(ctx context.Context, _ *struct{}) (*foldersOutput, error) {
	fs, err := h.d.Briefs.Folders(ctx)
	if err != nil {
		return nil, h.fail(err)
	}
	return &foldersOutput{fs}, nil
}

func (h handlers) createFolder(ctx context.Context, in *folderInput) (*folderOutput, error) {
	f, err := h.d.Briefs.CreateFolder(ctx, in.Body.Name, time.Now())
	if err != nil {
		return nil, h.fail(err)
	}
	return &folderOutput{f}, nil
}

func (h handlers) renameFolder(ctx context.Context, in *renameInput) (*folderOutput, error) {
	f, err := h.d.Briefs.RenameFolder(ctx, in.ID, in.Body.Name)
	if err != nil {
		return nil, h.fail(err)
	}
	return &folderOutput{f}, nil
}

func (h handlers) deleteFolder(ctx context.Context, in *folderID) (*struct{}, error) {
	return nil, h.fail(h.d.Briefs.DeleteFolder(ctx, in.ID))
}

func (h handlers) moveBrief(ctx context.Context, in *moveInput) (*struct{}, error) {
	return nil, h.fail(h.d.Briefs.Move(ctx, in.ID, in.Body.FolderID))
}

func (h handlers) deleteBrief(ctx context.Context, in *briefID) (*struct{}, error) {
	c, err := h.d.Campaigns.ForBrief(ctx, in.ID)
	switch {
	case errors.Is(err, campaign.ErrNotFound):
	case err != nil:
		return nil, h.fail(err)
	case c.Campaign.Status == campaign.Sending || c.Campaign.Status == campaign.Paused:
		return nil, huma.Error409Conflict(ErrStillSending.Error())
	}
	return nil, h.fail(h.d.Briefs.Delete(ctx, in.ID, time.Now()))
}
