package api

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func (s *Server) serveAsset(c *gin.Context) {
	if !s.authorizeAssetRequest(c) {
		return
	}
	requested := c.Query("path")
	if strings.TrimSpace(requested) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "path query parameter required"})
		return
	}

	base := filepath.Clean(s.config.MediaPath)
	cleaned := filepath.Clean(requested)
	if filepath.IsAbs(cleaned) {
		// convert to relative
		if strings.HasPrefix(cleaned, base) {
			if rel, err := filepath.Rel(base, cleaned); err == nil {
				cleaned = rel
			}
		} else {
			c.JSON(http.StatusForbidden, gin.H{"error": "invalid path"})
			return
		}
	}

	full := filepath.Join(base, cleaned)
	full = filepath.Clean(full)
	if !strings.HasPrefix(full, base) {
		c.JSON(http.StatusForbidden, gin.H{"error": "invalid path"})
		return
	}

	if _, err := os.Stat(full); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "asset not found"})
		return
	}

	http.ServeFile(c.Writer, c.Request, full)
}

func (s *Server) authorizeAssetRequest(c *gin.Context) bool {
	tokenString := c.Query("token")
	if tokenString == "" {
		header := c.GetHeader("Authorization")
		if strings.HasPrefix(header, "Bearer ") {
			tokenString = header[7:]
		}
	}
	if tokenString == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "token required"})
		return false
	}
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.config.JWTSecret), nil
	})
	if err != nil || !token.Valid {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		return false
	}
	return true
}
