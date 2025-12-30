package models

import "gorm.io/gorm"

type Media struct {
	gorm.Model
	Filename    string `json:"filename"`
	FilePath    string `gorm:"uniqueIndex" json:"file_path"` 
	MediaType   string `json:"media_type"` // "image" or "video"
	MimeType    string `json:"mime_type"`
	Category    string `json:"category"`   // <--- Add this line
	FileSize    int64  `json:"file_size"`
	Title       string `json:"title"`
	Description string `json:"description"`
	UserID      uint   `json:"user_id"`
}