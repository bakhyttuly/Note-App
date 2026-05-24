package handlers

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"searchservice/models"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var db *gorm.DB

func init() {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "host=localhost user=postgres password=akzharkyn dbname=noteapp port=5432 sslmode=disable"
	}

	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("[SearchService] Failed to connect to database: %v", err)
	}

	db = database
	fmt.Println("[SearchService] Database connected successfully")
}
func SearchNotes(c *gin.Context) {
	query := strings.TrimSpace(c.Query("q"))
	categoryID := c.Query("category_id")

	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Query parameter 'q' is required"})
		return
	}

	var notes []models.Note

	dbQuery := db.Preload("Category")

	searchPattern := "%" + query + "%"
	dbQuery = dbQuery.Where("title ILIKE ? OR content ILIKE ?", searchPattern, searchPattern)

	if categoryID != "" {
		dbQuery = dbQuery.Where("category_id = ?", categoryID)
	}

	if err := dbQuery.Find(&notes).Error; err != nil {
		log.Printf("[SearchService] DB error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to search notes"})
		return
	}

	c.JSON(http.StatusOK, models.SearchResult{
		Query:   query,
		Total:   len(notes),
		Results: notes,
	})
}
