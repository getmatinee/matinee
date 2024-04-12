package api

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/goflix/backend/internal/models"
	"github.com/google/uuid"
)

func (s *Server) listProfiles(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found"})
		return
	}

	uid, err := uuid.Parse(userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	rows, err := s.db.Query(`
		SELECT id, user_id, name, avatar_url, is_child, parental_rating_limit,
		       preferred_audio_language, preferred_subtitle_language,
		       created_at, updated_at
		FROM profiles WHERE user_id = $1 ORDER BY created_at
	`, uid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to query profiles"})
		return
	}
	defer rows.Close()

	var profiles []models.Profile
	for rows.Next() {
		var p models.Profile
		err := rows.Scan(
			&p.ID, &p.UserID, &p.Name, &p.AvatarURL, &p.IsChild,
			&p.ParentalRatingLimit, &p.PreferredAudioLang, &p.PreferredSubtitleLang,
			&p.CreatedAt, &p.UpdatedAt,
		)
		if err != nil {
			continue
		}
		profiles = append(profiles, p)
	}

	c.JSON(http.StatusOK, profiles)
}

func (s *Server) createProfile(c *gin.Context) {
	userID := c.GetString("user_id")
	uid, err := uuid.Parse(userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	var p models.Profile
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	p.ID = uuid.New()
	p.UserID = uid

	_, err = s.db.Exec(`
		INSERT INTO profiles (id, user_id, name, avatar_url, is_child, parental_rating_limit, preferred_audio_language, preferred_subtitle_language)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, p.ID, p.UserID, p.Name, p.AvatarURL, p.IsChild, p.ParentalRatingLimit, p.PreferredAudioLang, p.PreferredSubtitleLang)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create profile"})
		return
	}

	c.JSON(http.StatusCreated, p)
}

func (s *Server) updateProfile(c *gin.Context) {
	id := c.Param("id")
	profileID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid profile ID"})
		return
	}

	userID := c.GetString("user_id")
	uid, err := uuid.Parse(userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	var p models.Profile
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Verify ownership
	var ownerID uuid.UUID
	err = s.db.QueryRow("SELECT user_id FROM profiles WHERE id = $1", profileID).Scan(&ownerID)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Profile not found"})
		return
	}
	if ownerID != uid {
		c.JSON(http.StatusForbidden, gin.H{"error": "Not authorized"})
		return
	}

	_, err = s.db.Exec(`
		UPDATE profiles
		SET name = $1,
		    avatar_url = $2,
		    is_child = $3,
		    parental_rating_limit = $4,
		    preferred_audio_language = $5,
		    preferred_subtitle_language = $6,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $7
	`, p.Name, p.AvatarURL, p.IsChild, p.ParentalRatingLimit, p.PreferredAudioLang, p.PreferredSubtitleLang, profileID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update profile"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Profile updated successfully"})
}

func (s *Server) deleteProfile(c *gin.Context) {
	id := c.Param("id")
	profileID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid profile ID"})
		return
	}

	userID := c.GetString("user_id")
	uid, err := uuid.Parse(userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	// Verify ownership
	var ownerID uuid.UUID
	err = s.db.QueryRow("SELECT user_id FROM profiles WHERE id = $1", profileID).Scan(&ownerID)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Profile not found"})
		return
	}
	if ownerID != uid {
		c.JSON(http.StatusForbidden, gin.H{"error": "Not authorized"})
		return
	}

	_, err = s.db.Exec("DELETE FROM profiles WHERE id = $1", profileID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete profile"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Profile deleted successfully"})
}
