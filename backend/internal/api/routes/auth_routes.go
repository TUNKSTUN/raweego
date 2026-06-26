package routes

import (
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/raweego/backend/internal/api/response"
)

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func SetupAuthRoutes(r *gin.RouterGroup) {
	auth := r.Group("/auth")

	// @Summary Admin Login Bypass
	// @Description Provides a static JWT for the default admin/admin testing account
	// @Tags Auth
	// @Accept json
	// @Produce json
	// @Param request body LoginRequest true "Login Credentials"
	// @Success 200 {object} map[string]interface{}
	// @Failure 401 {object} map[string]interface{}
	// @Router /auth/login [post]
	auth.POST("/login", func(c *gin.Context) {
		var req LoginRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Error(c, http.StatusBadRequest, "Invalid request body")
			return
		}

		// Hardcoded bypass for APK testing
		if req.Username == "admin" && req.Password == "admin" {
			secret := os.Getenv("SUPABASE_JWT_SECRET")
			if secret == "" {
				response.Error(c, http.StatusInternalServerError, "JWT secret not configured")
				return
			}

			// Generate a static UUID for the admin user
			adminID := uuid.NewMD5(uuid.NameSpaceOID, []byte("admin-user")).String()

			token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
				"sub":  adminID,
				"role": "authenticated",
				"exp":  time.Now().Add(time.Hour * 72).Unix(),
			})

			tokenString, err := token.SignedString([]byte(secret))
			if err != nil {
				response.Error(c, http.StatusInternalServerError, "Failed to generate token")
				return
			}

			response.Success(c, gin.H{
				"token":   tokenString,
				"user_id": adminID,
			})
			return
		}

		response.Error(c, http.StatusUnauthorized, "Invalid credentials")
	})
}
