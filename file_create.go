package client

import (
	"context"
	"encoding/json"
	"net/http"
)

// CreateFileParams are the parameters to Client.CreateFile.
type CreateFileParams struct {
	// UploadID is the upload ID that BeginFileUpload returned.
	UploadID string `json:"upload_id"`

	// FileName is the file's name, which the AI agent sees: 1 to 200 characters,
	// with no slashes and no space at either end. Keep the extension and leave
	// out personal data.
	FileName string `json:"file_name"`

	// Ref is the name a back-office test case uses to list this file as an
	// attachment, as file_ref. It is made of letters, digits, `_` and `-`,
	// starts with a letter or digit, and is at most 100 characters. It must be
	// different from the ref of every other file in your company, and it never
	// changes. Leave it empty to have one made from FileName.
	Ref string `json:"ref,omitempty"`

	// Title is a short name for the image, at most 100 characters. Required
	// for FilePurposeAgentMedia.
	Title string `json:"title,omitempty"`

	// Description says what the image shows, at most 500 characters. Required
	// for FilePurposeAgentMedia.
	Description string `json:"description,omitempty"`

	// Purposes says what the file is for, each purpose at most once. Leave it
	// empty for FilePurposeTestCase.
	Purposes []FilePurpose `json:"purposes,omitempty"`
}

// CreateFile turns an uploaded file into a workspace file. The file is checked
// here: PNG, JPEG, WebP, HEIC, HEIF and PDF are accepted, up to the upload's
// MaxBytes, and plain text and CSV are refused. A HEIC or HEIF image is stored
// as JPEG. An agent media file must be a PNG, JPEG, GIF or WebP image, and
// needs a Title and a Description.
//
// Calling this again with the same UploadID returns the same file if you leave
// out Ref or send the same one. A different Ref, or an upload whose file has
// since been deleted, returns a 400 error. A Ref that another file already
// holds is refused.
func (c *Client) CreateFile(ctx context.Context, p *CreateFileParams) (*File, error) {
	rsp, err := c.makeRequest(ctx, http.MethodPost, "files", p)
	if err != nil {
		return nil, err
	}
	defer rsp.Body.Close()

	if err := responseError(rsp); err != nil {
		return nil, err
	}

	var file File
	if err := json.NewDecoder(rsp.Body).Decode(&file); err != nil {
		return nil, err
	}
	return &file, nil
}
