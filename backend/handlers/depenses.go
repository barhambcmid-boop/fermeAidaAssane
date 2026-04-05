package handlers

import (
	"encoding/json"
	"net/http"

	"ferme-aida-assane/backend/firebase"
	"ferme-aida-assane/backend/models"
	"github.com/gin-gonic/gin"
)

func ListDepenses(dc *firebase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		debut := c.Query("debut")
		fin := c.Query("fin")
		module := c.Query("module")

		var (
			data json.RawMessage
			err  error
		)

		switch {
		case module != "":
			data, err = dc.ExecuteQuery(c, "DepensesParModule", map[string]any{"module": module})
		case debut != "" && fin != "":
			data, err = dc.ExecuteQuery(c, "DepensesPeriode", map[string]any{"debut": debut, "fin": fin})
		default:
			c.JSON(http.StatusBadRequest, gin.H{"error": "paramètre 'module' ou 'debut'+'fin' requis"})
			return
		}

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusOK, "application/json", data)
	}
}

func CreateDepense(dc *firebase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.AjouterDepenseRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		vars := map[string]any{
			"dateDepense":    req.DateDepense,
			"categorieId":    req.CategorieID,
			"module":         req.Module,
			"montant":        req.Montant,
			"description":    req.Description,
			"lotId":          req.LotID,
			"vacheId":        req.VacheID,
			"contactId":      req.ContactID,
			"modePaiement":   req.ModePaiement,
			"statutPaiement": req.StatutPaiement,
			"justificatif":   req.Justificatif,
			"notes":          req.Notes,
		}
		data, err := dc.ExecuteMutation(c, "AjouterDepense", vars)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusCreated, "application/json", data)
	}
}

func DeleteDepense(dc *firebase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		data, err := dc.ExecuteMutation(c, "SupprimerDepense", map[string]any{"id": c.Param("id")})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusOK, "application/json", data)
	}
}

func CreateCategorie(dc *firebase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.AjouterCategorieRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		vars := map[string]any{
			"nom":    req.Nom,
			"module": req.Module,
			"icone":  req.Icone,
		}
		data, err := dc.ExecuteMutation(c, "AjouterCategorie", vars)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusCreated, "application/json", data)
	}
}
