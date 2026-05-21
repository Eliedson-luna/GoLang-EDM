package model

import "time"

type FileExtension struct {
	ID           int       `json:"id"`
	Name         string    `json:"name"`
	IsAccepted   bool      `json:"is_accepted"`
	CreatedAt    time.Time `json:"created_at"`
	LastModified time.Time `json:"last_modified"`
}
