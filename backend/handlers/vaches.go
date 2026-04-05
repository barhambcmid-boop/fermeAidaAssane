package handlers

import (
	"net/http"

	"ferme-aida-assane/backend/firebase"
	"ferme-aida-assane/backend/models"
	"github.com/gin-gonic/gin"
)

func ListVaches(dc *firebase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		operation := "ListVaches"
		if c.Query("actives") == "true" {
			operation = "ListVachesActives"
		}
		data, err := dc.ExecuteQuery(c, operation, nil)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusOK, "application/json", data)
	}
}

func GetVache(dc *firebase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		data, err := dc.ExecuteQuery(c, "GetVacheDetail", map[string]any{"id": c.Param("id")})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusOK, "application/json", data)
	}
}

func CreateVache(dc *firebase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.CreateVacheRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		vars := map[string]any{
			"dateEntree":      req.DateEntree,
			"nom":             req.Nom,
			"numeroTag":       req.NumeroTag,
			"race":            req.Race,
			"dateNaissance":   nilIfEmptyStr(req.DateNaissance),
			"coutAcquisition": req.CoutAcquisition,
			"statut":          req.Statut,
			"contactId":       req.ContactID,
			"notes":           req.Notes,
		}
		data, err := dc.ExecuteMutation(c, "AjouterVache", vars)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusCreated, "application/json", data)
	}
}

func ChangerStatutVache(dc *firebase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var body struct {
			Statut models.StatutVache `json:"statut" binding:"required"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		data, err := dc.ExecuteMutation(c, "ChangerStatutVache", map[string]any{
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

// ── Traites ───────────────────────────────────────────────────────────────────

func EnregistrerTraite(dc *firebase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.EnregistrerTraiteRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		vars := map[string]any{
			"vacheId":    req.VacheID,
			"dateTraite": req.DateTraite,
			"session":    req.Session,
			"litres":     req.Litres,
			"qualite":    nilIfEmptyStr(req.Qualite),
			"notes":      req.Notes,
		}
		data, err := dc.ExecuteMutation(c, "EnregistrerTraite", vars)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusCreated, "application/json", data)
	}
}

func TraitesPeriode(dc *firebase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		debut := c.Query("debut")
		fin := c.Query("fin")
		if debut == "" || fin == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "paramètres 'debut' et 'fin' requis (YYYY-MM-DD)"})
			return
		}
		data, err := dc.ExecuteQuery(c, "TraitesPeriode", map[string]any{"debut": debut, "fin": fin})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusOK, "application/json", data)
	}
}

// ── Ventes de lait ────────────────────────────────────────────────────────────

func VendreLait(dc *firebase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.VendreLaitRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		total := req.Litres * req.PrixLitre
		vars := map[string]any{
			"dateVente":      req.DateVente,
			"litres":         req.Litres,
			"prixLitre":      req.PrixLitre,
			"montantTotal":   total,
			"typeVente":      req.TypeVente,
			"contactId":      req.ContactID,
			"modePaiement":   req.ModePaiement,
			"statutPaiement": req.StatutPaiement,
			"notes":          req.Notes,
		}
		data, err := dc.ExecuteMutation(c, "VendreLait", vars)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusCreated, "application/json", data)
	}
}

// ── Gestations ────────────────────────────────────────────────────────────────

func GestationsEnCours(dc *firebase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		data, err := dc.ExecuteQuery(c, "GestationsEnCours", nil)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusOK, "application/json", data)
	}
}

func EnregistrerGestation(dc *firebase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var body struct {
			VacheID        string `json:"vacheId" binding:"required"`
			DateSaillie    string `json:"dateSaillie" binding:"required"`
			TypeSaillie    string `json:"typeSaillie" binding:"required"`
			DateVelagePrev string `json:"dateVelagePrev"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		vars := map[string]any{
			"vacheId":        body.VacheID,
			"dateSaillie":    body.DateSaillie,
			"typeSaillie":    body.TypeSaillie,
			"dateVelagePrev": nilIfEmptyStr(body.DateVelagePrev),
		}
		data, err := dc.ExecuteMutation(c, "EnregistrerGestation", vars)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusCreated, "application/json", data)
	}
}

func EnregistrerVelage(dc *firebase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var body struct {
			DateVelageReel string  `json:"dateVelageReel" binding:"required"`
			Resultat       string  `json:"resultat" binding:"required"`
			SexeVeau       string  `json:"sexeVeau"`
			PoidsVeauKg    float64 `json:"poidsVeauKg"`
			Notes          string  `json:"notes"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		vars := map[string]any{
			"id":             c.Param("id"),
			"dateVelageReel": body.DateVelageReel,
			"resultat":       body.Resultat,
			"sexeVeau":       nilIfEmptyStr(body.SexeVeau),
			"poidsVeauKg":    body.PoidsVeauKg,
			"notes":          body.Notes,
		}
		data, err := dc.ExecuteMutation(c, "EnregistrerVelage", vars)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusOK, "application/json", data)
	}
}

// ── Soins vétérinaires ────────────────────────────────────────────────────────

func SoinsAVenir(dc *firebase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		data, err := dc.ExecuteQuery(c, "SoinsAVenir", nil)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusOK, "application/json", data)
	}
}

func AjouterSoin(dc *firebase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var body struct {
			VacheID     string  `json:"vacheId" binding:"required"`
			DateSoin    string  `json:"dateSoin" binding:"required"`
			TypeSoin    string  `json:"typeSoin" binding:"required"`
			Description string  `json:"description"`
			Veterinaire string  `json:"veterinaire"`
			Cout        float64 `json:"cout"`
			ProchainRdv string  `json:"prochainRdv"`
			Notes       string  `json:"notes"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		vars := map[string]any{
			"vacheId":     body.VacheID,
			"dateSoin":    body.DateSoin,
			"typeSoin":    body.TypeSoin,
			"description": body.Description,
			"veterinaire": body.Veterinaire,
			"cout":        body.Cout,
			"prochainRdv": nilIfEmptyStr(body.ProchainRdv),
			"notes":       body.Notes,
		}
		data, err := dc.ExecuteMutation(c, "AjouterSoinVeterinaire", vars)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusCreated, "application/json", data)
	}
}

// ── Vues ──────────────────────────────────────────────────────────────────────

func ProductionParVache(dc *firebase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		data, err := dc.ExecuteQuery(c, "ProductionParVache", nil)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusOK, "application/json", data)
	}
}

func VelagesAVenir(dc *firebase.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		data, err := dc.ExecuteQuery(c, "VelagesAVenir", nil)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusOK, "application/json", data)
	}
}

func nilIfEmptyStr(s string) any {
	if s == "" {
		return nil
	}
	return s
}
