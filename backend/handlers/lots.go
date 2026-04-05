package handlers

import (
	"net/http"

	"ferme-aida-assane/backend/firebase"
	"ferme-aida-assane/backend/models"
	"github.com/gin-gonic/gin"
)

func ListLots(dc *firebase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		operation := "ListLots"
		if c.Query("actifs") == "true" {
			operation = "ListLotsActifs"
		}
		data, err := dc.ExecuteQuery(c, operation, nil)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusOK, "application/json", data)
	}
}

func GetLot(dc *firebase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		data, err := dc.ExecuteQuery(c, "GetLotDetail", map[string]any{"id": c.Param("id")})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusOK, "application/json", data)
	}
}

func CreateLot(dc *firebase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.CreateLotRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		vars := map[string]any{
			"nom":             req.Nom,
			"type":            req.Type,
			"nbInitial":       req.NbInitial,
			"race":            req.Race,
			"dateEntree":      req.DateEntree,
			"coutAcquisition": req.CoutAcquisition,
			"notes":           req.Notes,
		}
		data, err := dc.ExecuteMutation(c, "AjouterLot", vars)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusCreated, "application/json", data)
	}
}

func UpdateEffectifLot(dc *firebase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var body struct {
			NbActuel int `json:"nbActuel" binding:"required"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		data, err := dc.ExecuteMutation(c, "MettreAJourEffectifLot", map[string]any{
			"id":       c.Param("id"),
			"nbActuel": body.NbActuel,
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusOK, "application/json", data)
	}
}

func ChangerStatutLot(dc *firebase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var body struct {
			Statut models.StatutLot `json:"statut" binding:"required"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		data, err := dc.ExecuteMutation(c, "ChangerStatutLot", map[string]any{
			"id":     c.Param("id"),
			"statut": body.Statut,
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusOK, "application/json", data)
	}
}

// ── Production d'œufs ─────────────────────────────────────────────────────────

func EnregistrerProduction(dc *firebase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.EnregistrerProductionRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		vars := map[string]any{
			"lotId":    req.LotID,
			"dateProd": req.DateProd,
			"nbOeufs":  req.NbOeufs,
			"nbCasses": req.NbCasses,
			"notes":    req.Notes,
		}
		data, err := dc.ExecuteMutation(c, "EnregistrerProduction", vars)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusCreated, "application/json", data)
	}
}

func ProductionOeufsParLot(dc *firebase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		data, err := dc.ExecuteQuery(c, "ProductionOeufsParLot", map[string]any{"lotId": c.Param("id")})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusOK, "application/json", data)
	}
}

func ProductionOeufsPeriode(dc *firebase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		debut := c.Query("debut")
		fin := c.Query("fin")
		if debut == "" || fin == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "paramètres 'debut' et 'fin' requis (YYYY-MM-DD)"})
			return
		}
		data, err := dc.ExecuteQuery(c, "ProductionOeufsPeriode", map[string]any{"debut": debut, "fin": fin})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusOK, "application/json", data)
	}
}

// ── Ventes ────────────────────────────────────────────────────────────────────

func VendreOeufs(dc *firebase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.VendreOeufsRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		total := float64(req.Quantite) * req.PrixUnitaire
		vars := map[string]any{
			"dateVente":      req.DateVente,
			"quantite":       req.Quantite,
			"prixUnitaire":   req.PrixUnitaire,
			"montantTotal":   total,
			"lotId":          req.LotID,
			"contactId":      req.ContactID,
			"modePaiement":   req.ModePaiement,
			"statutPaiement": req.StatutPaiement,
			"notes":          req.Notes,
		}
		data, err := dc.ExecuteMutation(c, "VendreOeufs", vars)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusCreated, "application/json", data)
	}
}

func VendrePoules(dc *firebase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.VendrePoulesRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		total := float64(req.Quantite) * req.PrixUnitaire
		vars := map[string]any{
			"dateVente":      req.DateVente,
			"quantite":       req.Quantite,
			"prixUnitaire":   req.PrixUnitaire,
			"montantTotal":   total,
			"motif":          req.Motif,
			"lotId":          req.LotID,
			"contactId":      req.ContactID,
			"modePaiement":   req.ModePaiement,
			"statutPaiement": req.StatutPaiement,
		}
		data, err := dc.ExecuteMutation(c, "VendrePoules", vars)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusCreated, "application/json", data)
	}
}

func ListVentesOeufs(dc *firebase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		vars := map[string]any{
			"debut": nilIfEmpty(c.Query("debut")),
			"fin":   nilIfEmpty(c.Query("fin")),
		}
		data, err := dc.ExecuteQuery(c, "VentesOeufs", vars)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusOK, "application/json", data)
	}
}

func CreancesImpayees(dc *firebase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		data, err := dc.ExecuteQuery(c, "CreancesImpayees", nil)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusOK, "application/json", data)
	}
}

func nilIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}
