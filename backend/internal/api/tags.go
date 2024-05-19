package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/goflix/backend/internal/models"
)

func (s *Server) listTags(c *gin.Context) {
	rows, err := s.db.Query("SELECT id, name, color, created_at FROM tags ORDER BY name")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to query tags"})
		return
	}
	defer rows.Close()

	var tags []models.Tag
	for rows.Next() {
		var t models.Tag
		err := rows.Scan(&t.ID, &t.Name, &t.Color, &t.CreatedAt)
		if err != nil {
			continue
		}
		tags = append(tags, t)
	}

	c.JSON(http.StatusOK, tags)
}

func (s *Server) createTag(c *gin.Context) {
	var t models.Tag
	if err := c.ShouldBindJSON(&t); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	t.ID = uuid.New()
	_, err := s.db.Exec("INSERT INTO tags (id, name, color) VALUES ($1, $2, $3)", t.ID, t.Name, t.Color)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create tag"})
		return
	}

	c.JSON(http.StatusCreated, t)
}

func (s *Server) updateTag(c *gin.Context) {
	id := c.Param("id")
	tagID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid tag ID"})
		return
	}

	var t models.Tag
	if err := c.ShouldBindJSON(&t); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	_, err = s.db.Exec("UPDATE tags SET name = $1, color = $2 WHERE id = $3", t.Name, t.Color, tagID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update tag"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Tag updated successfully"})
}

func (s *Server) deleteTag(c *gin.Context) {
	id := c.Param("id")
	tagID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid tag ID"})
		return
	}

	_, err = s.db.Exec("DELETE FROM tags WHERE id = $1", tagID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete tag"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Tag deleted successfully"})
}

func (s *Server) listGenres(c *gin.Context) {
	rows, err := s.db.Query("SELECT id, name, created_at FROM genres ORDER BY name")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to query genres"})
		return
	}
	defer rows.Close()

	var genres []models.Genre
	for rows.Next() {
		var g models.Genre
		err := rows.Scan(&g.ID, &g.Name, &g.CreatedAt)
		if err != nil {
			continue
		}
		genres = append(genres, g)
	}

	c.JSON(http.StatusOK, genres)
}

func (s *Server) createRating(c *gin.Context) {
	var r models.Rating
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	r.ID = uuid.New()
	_, err := s.db.Exec(`
		INSERT INTO ratings (id, media_id, profile_id, rating)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (media_id, profile_id) DO UPDATE SET rating = $4, updated_at = CURRENT_TIMESTAMP
	`, r.ID, r.MediaID, r.ProfileID, r.Rating)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create rating"})
		return
	}

	c.JSON(http.StatusCreated, r)
}

func (s *Server) updateRating(c *gin.Context) {
	id := c.Param("id")
	ratingID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid rating ID"})
		return
	}

	var r models.Rating
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	_, err = s.db.Exec("UPDATE ratings SET rating = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2", r.Rating, ratingID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update rating"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Rating updated successfully"})
}

func (s *Server) deleteRating(c *gin.Context) {
	id := c.Param("id")
	ratingID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid rating ID"})
		return
	}

	_, err = s.db.Exec("DELETE FROM ratings WHERE id = $1", ratingID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete rating"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Rating deleted successfully"})
}

