package handlers

import (
	"context"
	"fmt"
	"math/rand"
	"net/http"

	"ferme-aida-assane/backend/auth"
	"ferme-aida-assane/backend/firebase"
	"github.com/gin-gonic/gin"
)

// GetMe retourne le profil de l'utilisateur connecté.
func GetMe(dc *firebase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		uid, _ := c.Get("uid")
		data, err := dc.ExecuteQuery(c, "GetUtilisateurByUid", map[string]any{"uid": uid})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusOK, "application/json", data)
	}
}

// ListUsers retourne tous les profils utilisateurs.
func ListUsers(dc *firebase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		data, err := dc.ExecuteQuery(c, "ListUtilisateurs", nil)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusOK, "application/json", data)
	}
}

// CreateUser crée un utilisateur Firebase Auth + profil en base.
func CreateUser(dc *firebase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Email string `json:"email" binding:"required"`
			Nom   string `json:"nom"   binding:"required"`
			Role  string `json:"role"  binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Génère un mot de passe temporaire
		tmpPassword := fmt.Sprintf("Ferme%s%d!", req.Nom[:1], rand.Intn(9000)+1000)

		// Crée l'utilisateur dans Firebase Auth
		userRecord, err := auth.CreateUser(context.Background(), req.Email, tmpPassword, req.Nom)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Firebase Auth : " + err.Error()})
			return
		}

		// Définit les custom claims (rôle)
		if err := auth.SetCustomClaims(context.Background(), userRecord.UID, map[string]any{
			"role":  req.Role,
			"actif": true,
		}); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Custom claims : " + err.Error()})
			return
		}

		// Enregistre le profil en base
		creatorUID, _ := c.Get("uid")
		vars := map[string]any{
			"uid":       userRecord.UID,
			"email":     req.Email,
			"nom":       req.Nom,
			"role":      req.Role,
			"createdBy": creatorUID,
		}
		data, err := dc.ExecuteMutation(c, "CreerProfilUtilisateur", vars)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Génère le lien de réinitialisation du mot de passe
		resetLink, _ := auth.GeneratePasswordResetLink(context.Background(), req.Email)

		c.JSON(http.StatusCreated, gin.H{
			"profil":     data,
			"uid":        userRecord.UID,
			"resetLink":  resetLink,
			"tmpPassword": tmpPassword,
		})
	}
}

// UpdateUserRole modifie le rôle d'un utilisateur.
func UpdateUserRole(dc *firebase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var req struct {
			Role string `json:"role" binding:"required"`
			UID  string `json:"uid"  binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Mise à jour custom claims Firebase
		if err := auth.SetCustomClaims(context.Background(), req.UID, map[string]any{
			"role":  req.Role,
			"actif": true,
		}); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		data, err := dc.ExecuteMutation(c, "ModifierRoleUtilisateur", map[string]any{
			"id":   id,
			"role": req.Role,
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusOK, "application/json", data)
	}
}

// ToggleUserActive active ou désactive un utilisateur.
func ToggleUserActive(dc *firebase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var req struct {
			Actif bool   `json:"actif"`
			UID   string `json:"uid" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Mise à jour custom claims
		if err := auth.SetCustomClaims(context.Background(), req.UID, map[string]any{
			"actif": req.Actif,
		}); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		data, err := dc.ExecuteMutation(c, "ToggleActifUtilisateur", map[string]any{
			"id":    id,
			"actif": req.Actif,
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusOK, "application/json", data)
	}
}
