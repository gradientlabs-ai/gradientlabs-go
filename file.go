package client

import "time"

// FilePurpose says what a file is for.
type FilePurpose string

const (
	// FilePurposeTestCase is a file that can be attached to a back-office test
	// case.
	FilePurposeTestCase FilePurpose = "test_case"

	// FilePurposeAgentMedia is a PNG, JPEG, GIF or WebP image with a title and
	// a description.
	FilePurposeAgentMedia FilePurpose = "agent_media"
)

// File is a file your company uploaded once. A back-office test case lists it
// as an attachment by its Ref. A file never changes: new content is a new
// upload with a new ID.
type File struct {
	// ID is the file's unique identifier.
	ID string `json:"id"`

	// Ref is the name a back-office test case uses to list the file as an
	// attachment, as file_ref. It never changes, and it is freed when the file
	// is deleted.
	Ref string `json:"ref"`

	// FileName is the name the file was uploaded with, which the AI agent sees.
	FileName string `json:"file_name"`

	// ContentType is the file's type, read from its contents. A HEIC or HEIF
	// image is stored as JPEG, so it shows image/jpeg.
	ContentType string `json:"content_type"`

	// SizeBytes is the file's size in bytes.
	SizeBytes int64 `json:"size_bytes"`

	// Created is when the file was uploaded.
	Created time.Time `json:"created"`

	// Title is a short name for the file, at most 100 characters. Agent media
	// always has one.
	Title string `json:"title"`

	// Description says what the file shows, at most 500 characters. Agent
	// media always has one.
	Description string `json:"description"`

	// Purposes says what the file is for.
	Purposes []FilePurpose `json:"purposes"`
}
