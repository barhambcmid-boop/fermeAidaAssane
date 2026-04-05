package main

import (
	"context"
	"log"
	"os"

	"ferme-aida-assane/backend/auth"
	"ferme-aida-assane/backend/firebase"
	"ferme-aida-assane/backend/handlers"
	"github.com/gin-gonic/gin"
)

func main() {
	ctx := context.Background()

	// Initialise Firebase Admin SDK (pour auth)
	if err := auth.Init(ctx); err != nil {
		log.Fatalf("firebase admin: %v", err)
	}

	dc, err := firebase.NewClient(ctx)
	if err != nil {
		log.Fatalf("firebase client: %v", err)
	}

	r := gin.Default()

	// ── Santé (public) ────────────────────────────────────────────────────────
	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })

	api := r.Group("/api/v1")

	// ── Authentification (public — vérification token + profil) ──────────────
	api.GET("/auth/me", auth.Middleware(), handlers.GetMe(dc))

	// ── Routes protégées (token requis) ───────────────────────────────────────
	protected := api.Group("", auth.Middleware())

	// ── Admin — gestion des utilisateurs (SUPER_ADMIN uniquement) ────────────
	admin := protected.Group("/admin",
		auth.RequireRole("SUPER_ADMIN"),
	)
	admin.GET("/users", handlers.ListUsers(dc))
	admin.POST("/users", handlers.CreateUser(dc))
	admin.PATCH("/users/:id/role", handlers.UpdateUserRole(dc))
	admin.PATCH("/users/:id/toggle", handlers.ToggleUserActive(dc))

	// ── Contacts ───────────────────────────────────────────────────────────────
	contacts := protected.Group("/contacts")
	contacts.GET("", handlers.ListContacts(dc))
	contacts.POST("", handlers.CreateContact(dc))
	contacts.PATCH("/:id", handlers.UpdateContact(dc))

	// ── Module Poules ──────────────────────────────────────────────────────────
	lots := protected.Group("/lots")
	lots.GET("", handlers.ListLots(dc))
	lots.POST("", handlers.CreateLot(dc))
	lots.GET("/:id", handlers.GetLot(dc))
	lots.PATCH("/:id/effectif", handlers.UpdateEffectifLot(dc))
	lots.PATCH("/:id/statut", handlers.ChangerStatutLot(dc))
	lots.GET("/:id/production", handlers.ProductionOeufsParLot(dc))
	lots.POST("/production", handlers.EnregistrerProduction(dc))

	oeufs := protected.Group("/oeufs")
	oeufs.GET("/production", handlers.ProductionOeufsPeriode(dc))
	oeufs.GET("/ventes", handlers.ListVentesOeufs(dc))
	oeufs.POST("/ventes", handlers.VendreOeufs(dc))

	protected.POST("/poules/ventes", handlers.VendrePoules(dc))
	protected.GET("/ventes/impayees", handlers.CreancesImpayees(dc))

	// ── Module Bovins ──────────────────────────────────────────────────────────
	vaches := protected.Group("/vaches")
	vaches.GET("", handlers.ListVaches(dc))
	vaches.POST("", handlers.CreateVache(dc))
	vaches.GET("/:id", handlers.GetVache(dc))
	vaches.PATCH("/:id/statut", handlers.ChangerStatutVache(dc))

	traites := protected.Group("/traites")
	traites.POST("", handlers.EnregistrerTraite(dc))
	traites.GET("", handlers.TraitesPeriode(dc))

	lait := protected.Group("/lait")
	lait.POST("/ventes", handlers.VendreLait(dc))

	gestations := protected.Group("/gestations")
	gestations.GET("", handlers.GestationsEnCours(dc))
	gestations.POST("", handlers.EnregistrerGestation(dc))
	gestations.PATCH("/:id/velage", handlers.EnregistrerVelage(dc))

	soins := protected.Group("/soins")
	soins.GET("", handlers.SoinsAVenir(dc))
	soins.POST("", handlers.AjouterSoin(dc))

	stats := protected.Group("/stats")
	stats.GET("/production-par-vache", handlers.ProductionParVache(dc))
	stats.GET("/velages-a-venir", handlers.VelagesAVenir(dc))

	depenses := protected.Group("/depenses")
	depenses.GET("", handlers.ListDepenses(dc))
	depenses.POST("", handlers.CreateDepense(dc))
	depenses.DELETE("/:id", handlers.DeleteDepense(dc))

	categories := protected.Group("/categories")
	categories.POST("", handlers.CreateCategorie(dc))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Ferme API démarrée sur :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
