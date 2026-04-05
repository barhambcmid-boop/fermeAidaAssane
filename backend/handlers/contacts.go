package handlers

import (
	"net/http"

	"ferme-aida-assane/backend/firebase"
	"ferme-aida-assane/backend/models"
	"github.com/gin-gonic/gin"
)

func ListContacts(dc *firebase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		data, err := dc.ExecuteQuery(c, "ListContacts", nil)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusOK, "application/json", data)
	}
}

func CreateContact(dc *firebase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.CreateContactRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		vars := map[string]any{
			"nom":       req.Nom,
			"type":      req.Type,
			"telephone": req.Telephone,
			"localite":  req.Localite,
			"notes":     req.Notes,
		}
		data, err := dc.ExecuteMutation(c, "AjouterContact", vars)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusCreated, "application/json", data)
	}
}

func UpdateContact(dc *firebase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var req models.UpdateContactRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		vars := map[string]any{
			"id":        id,
			"nom":       req.Nom,
			"type":      req.Type,
			"telephone": req.Telephone,
			"localite":  req.Localite,
		}
		data, err := dc.ExecuteMutation(c, "ModifierContact", vars)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusOK, "application/json", data)
	}
}
