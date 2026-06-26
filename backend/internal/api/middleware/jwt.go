package middleware

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

var (
	kf     keyfunc.Keyfunc
	kfOnce sync.Once
)

func SupabaseAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Missing authorization header"})
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization header format"})
			return
		}

		tokenString := parts[1]

		// Lazily initialize the JWKS fetcher (only happens once)
		kfOnce.Do(func() {
			jwksURL := os.Getenv("SUPABASE_JWKS_URL")
			if jwksURL == "" {
				jwksURL = "https://uhkcymzhgfuhlikcvcys.supabase.co/auth/v1/.well-known/jwks.json"
			}
			var err error
			kf, err = keyfunc.NewDefault([]string{jwksURL})
			if err != nil {
				log.Printf("Failed to initialize JWKS keyfunc: %v", err)
			}
		})

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			// If it's HMAC (old Supabase projects), use the secret
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); ok {
				secret := os.Getenv("SUPABASE_JWT_SECRET")
				if secret == "" {
					return nil, fmt.Errorf("JWT secret not configured for HMAC token")
				}
				return []byte(secret), nil
			}

			// If it's ES256 or RS256 (new Supabase projects), use the JWKS
			if kf != nil {
				return kf.Keyfunc(token)
			}

			return nil, fmt.Errorf("unexpected signing method and no JWKS configured: %v", token.Header["alg"])
		})

		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token", "details": err.Error()})
			return
		}

		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			userID, ok := claims["sub"].(string)
			if ok {
				c.Set("user_id", userID)
				c.Next()
				return
			}
		}

		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token claims"})
	}
}
