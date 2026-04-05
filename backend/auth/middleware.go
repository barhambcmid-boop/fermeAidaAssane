package auth

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type contextKey string

const UserKey contextKey = "firebase_user"

// RoleFromClaims extrait le rôle depuis les custom claims du token.
func RoleFromClaims(claims map[string]any) string {
	if r, ok := claims["role"].(string); ok {
		return r
	}
	return "LECTEUR"
}

// Middleware vérifie le Bearer token Firebase sur chaque requête.
func Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token manquant"})
			return
		}
		idToken := strings.TrimPrefix(header, "Bearer ")

		token, err := VerifyToken(context.Background(), idToken)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token invalide"})
			return
		}

		// Vérifie que l'utilisateur est actif (custom claim)
		if actif, ok := token.Claims["actif"].(bool); ok && !actif {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "compte désactivé"})
			return
		}

		c.Set("uid", token.UID)
		c.Set("role", RoleFromClaims(token.Claims))
		c.Set("email", token.Claims["email"])
		c.Next()
	}
}

// RequireRole vérifie que l'utilisateur a l'un des rôles autorisés.
func RequireRole(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]bool, len(roles))
	for _, r := range roles {
		allowed[r] = true
	}
	return func(c *gin.Context) {
		role, _ := c.Get("role")
		if !allowed[role.(string)] {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "accès refusé"})
			return
		}
		c.Next()
	}
}
