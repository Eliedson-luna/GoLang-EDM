package model

import "time"

type File struct {
	ID           int       `json:"id"`
	Name         string    `json:"name"`
	OriginalName string    `json:"original_name"`
	Size         int       `json:"size"`
	MimeType     string    `json:"mime_type"`
	IsLocked     bool      `json:"is_locked"`
	StoragePath  string    `json:"storage_path"`
	UploadedBy   int       `json:"uploaded_by"`
	ExtensionID  int       `json:"extension_id"`
	CreatedAt    time.Time `json:"created_at"`
	LastModified time.Time `json:"last_modified"`
}
