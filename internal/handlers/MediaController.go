package handlers

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"family-cloud/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type MediaFile struct {
	Name string `json:"name"`
	Path string `json:"path"`
	Type string `json:"type"` // "video" or "image"
	Size int64  `json:"size"`
}

// 1. ListMedia - Now a factory returning a gin.HandlerFunc
func ListMedia(db *gorm.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
        var media []models.Media
        // Query the database instead of scanning the disk (much faster!)
        if err := db.Find(&media).Error; err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve media"})
            return
        }
        c.JSON(http.StatusOK, media)
    }
}

// StreamMedia handles the binary data transfer
func StreamMedia(c *gin.Context) {
	// Get path from URL query, e.g., /api/stream?file=VIDEOS/doc.mp4
	filePath := c.Query("file")
	fullPath := filepath.Join("/mnt/storage", filePath)

	// Verify file exists
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
		return
	}

	// ServeFile automatically handles HTTP Range (crucial for scrubbing videos)
	c.File(fullPath)
}

// Helper function to resolve the "undefined: getMediaType" error
func getMediaType(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".webp", ".gif":
		return "image"
	case ".mp4", ".mkv", ".mov", ".avi":
		return "video"
	default:
		return "unknown"
	}
}

// ... (Keep your ListMedia and StreamMedia functions here) ...

func SyncDisk(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		root := "/mnt/storage/VIDEOS"
		err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if !info.IsDir() {
				rel, _ := filepath.Rel("/mnt/storage", path)
				var exists models.Media
				// Check if already in DB
				if err := db.Where("file_path = ?", rel).First(&exists).Error; err != nil {
					db.Create(&models.Media{
						Filename:  info.Name(),
						FilePath:  rel,
						MediaType: getMediaType(info.Name()),
						Category:  "Imported",
					})
				}
			}
			return nil
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, gin.H{"status": "Sync Complete"})
	}
}

func UploadMedia(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		file, err := c.FormFile("file")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "No file uploaded"})
			return
		}

		category := c.DefaultPostForm("category", "General")
		
		relPath := filepath.Join("uploads", category, file.Filename)
		fullPath := filepath.Join("/mnt/storage", relPath)

		if err := os.MkdirAll(filepath.Dir(fullPath), os.ModePerm); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Folder creation failed"})
			return
		}

		if err := c.SaveUploadedFile(file, fullPath); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Save failed"})
			return
		}

		newMedia := models.Media{
			Filename:  file.Filename,
			FilePath:  relPath,
			MediaType: getMediaType(file.Filename),
			Category:  category, // This works now!
			FileSize:  file.Size,
		}
		db.Create(&newMedia)
		c.JSON(http.StatusOK, newMedia)
	}
}

// UPDATE: Edit Metadata (Title/Description)
func UpdateMedia(db *gorm.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
        id := c.Param("id")
        var media models.Media
        if err := db.First(&media, id).Error; err != nil {
            c.JSON(404, gin.H{"error": "Media not found"})
            return
        }

        var input struct {
            Title       string `json:"title"`
            Description string `json:"description"`
        }
        c.BindJSON(&input)
        
        db.Model(&media).Updates(input)
        c.JSON(http.StatusOK, media)
    }
}

// DELETE: Remove from Disk and DB
func DeleteMedia(db *gorm.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
        id := c.Param("id")
        var media models.Media
        db.First(&media, id)

        // 1. Remove physical file
        fullPath := filepath.Join("/mnt/storage", media.FilePath)
        if err := os.Remove(fullPath); err != nil {
            // Log error but continue to clean DB if file is already gone
        }

        // 2. Remove DB record
        db.Delete(&media)
        c.JSON(http.StatusOK, gin.H{"message": "Media deleted successfully"})
    }
}