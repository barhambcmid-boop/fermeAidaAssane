package models

// ── Enums ─────────────────────────────────────────────────────────────────────

type TypeContact string

const (
	TypeContactAcheteur   TypeContact = "ACHETEUR"
	TypeContactFournisseur TypeContact = "FOURNISSEUR"
	TypeContactLesDeux    TypeContact = "LES_DEUX"
)

type ModuleElevage string

const (
	ModulePoules  ModuleElevage = "POULES"
	ModuleBovins  ModuleElevage = "BOVINS"
	ModuleCommun  ModuleElevage = "COMMUN"
)

type TypeLot string

const (
	TypeLotPondeuse TypeLot = "PONDEUSE"
	TypeLotChair    TypeLot = "CHAIR"
	TypeLotMixte    TypeLot = "MIXTE"
)

type StatutLot string

const (
	StatutLotActif  StatutLot = "ACTIF"
	StatutLotVendu  StatutLot = "VENDU"
	StatutLotLiquide StatutLot = "LIQUIDE"
)

type StatutVache string

const (
	StatutVacheActive   StatutVache = "ACTIVE"
	StatutVacheTarie    StatutVache = "TARIE"
	StatutVacheGestante StatutVache = "GESTANTE"
	StatutVacheVendue   StatutVache = "VENDUE"
	StatutVacheMorte    StatutVache = "MORTE"
)

type ModePaiement string

const (
	ModePaiementEspeces     ModePaiement = "ESPECES"
	ModePaiementMobileMoney ModePaiement = "MOBILE_MONEY"
	ModePaiementCredit      ModePaiement = "CREDIT"
	ModePaiementAutre       ModePaiement = "AUTRE"
)

type StatutPaiement string

const (
	StatutPaiementPaye      StatutPaiement = "PAYE"
	StatutPaiementEnAttente StatutPaiement = "EN_ATTENTE"
	StatutPaiementPartiel   StatutPaiement = "PARTIEL"
)

// ── Requêtes ─────────────────────────────────────────────────────────────────

type CreateContactRequest struct {
	Nom       string      `json:"nom" binding:"required"`
	Type      TypeContact `json:"type" binding:"required"`
	Telephone string      `json:"telephone"`
	Localite  string      `json:"localite"`
	Notes     string      `json:"notes"`
}

type UpdateContactRequest struct {
	Nom       *string      `json:"nom"`
	Type      *TypeContact `json:"type"`
	Telephone *string      `json:"telephone"`
	Localite  *string      `json:"localite"`
}

type CreateLotRequest struct {
	Nom              string    `json:"nom" binding:"required"`
	Type             TypeLot   `json:"type" binding:"required"`
	NbInitial        int       `json:"nbInitial" binding:"required,min=1"`
	Race             string    `json:"race"`
	DateEntree       string    `json:"dateEntree" binding:"required"`
	CoutAcquisition  *float64  `json:"coutAcquisition"`
	Notes            string    `json:"notes"`
}

type EnregistrerProductionRequest struct {
	LotID     string `json:"lotId" binding:"required"`
	DateProd  string `json:"dateProd" binding:"required"`
	NbOeufs   int    `json:"nbOeufs" binding:"required,min=0"`
	NbCasses  *int   `json:"nbCasses"`
	Notes     string `json:"notes"`
}

type VendreOeufsRequest struct {
	DateVente      string         `json:"dateVente" binding:"required"`
	Quantite       int            `json:"quantite" binding:"required,min=1"`
	PrixUnitaire   float64        `json:"prixUnitaire" binding:"required,min=0"`
	LotID          *string        `json:"lotId"`
	ContactID      *string        `json:"contactId"`
	ModePaiement   ModePaiement   `json:"modePaiement" binding:"required"`
	StatutPaiement StatutPaiement `json:"statutPaiement" binding:"required"`
	Notes          string         `json:"notes"`
}

type VendrePoulesRequest struct {
	DateVente      string         `json:"dateVente" binding:"required"`
	Quantite       int            `json:"quantite" binding:"required,min=1"`
	PrixUnitaire   float64        `json:"prixUnitaire" binding:"required,min=0"`
	Motif          string         `json:"motif" binding:"required"`
	LotID          *string        `json:"lotId"`
	ContactID      *string        `json:"contactId"`
	ModePaiement   ModePaiement   `json:"modePaiement" binding:"required"`
	StatutPaiement StatutPaiement `json:"statutPaiement" binding:"required"`
}

type CreateVacheRequest struct {
	DateEntree      string       `json:"dateEntree" binding:"required"`
	Nom             string       `json:"nom"`
	NumeroTag       string       `json:"numeroTag"`
	Race            string       `json:"race"`
	DateNaissance   string       `json:"dateNaissance"`
	CoutAcquisition *float64     `json:"coutAcquisition"`
	Statut          StatutVache  `json:"statut" binding:"required"`
	ContactID       *string      `json:"contactId"`
	Notes           string       `json:"notes"`
}

type EnregistrerTraiteRequest struct {
	VacheID    string  `json:"vacheId" binding:"required"`
	DateTraite string  `json:"dateTraite" binding:"required"`
	Session    string  `json:"session" binding:"required"`
	Litres     float64 `json:"litres" binding:"required,min=0"`
	Qualite    string  `json:"qualite"`
	Notes      string  `json:"notes"`
}

type VendreLaitRequest struct {
	DateVente      string         `json:"dateVente" binding:"required"`
	Litres         float64        `json:"litres" binding:"required,min=0"`
	PrixLitre      float64        `json:"prixLitre" binding:"required,min=0"`
	TypeVente      string         `json:"typeVente" binding:"required"`
	ContactID      *string        `json:"contactId"`
	ModePaiement   ModePaiement   `json:"modePaiement" binding:"required"`
	StatutPaiement StatutPaiement `json:"statutPaiement" binding:"required"`
	Notes          string         `json:"notes"`
}

type AjouterDepenseRequest struct {
	DateDepense    string         `json:"dateDepense" binding:"required"`
	CategorieID    string         `json:"categorieId" binding:"required"`
	Module         ModuleElevage  `json:"module" binding:"required"`
	Montant        float64        `json:"montant" binding:"required,min=0"`
	Description    string         `json:"description"`
	LotID          *string        `json:"lotId"`
	VacheID        *string        `json:"vacheId"`
	ContactID      *string        `json:"contactId"`
	ModePaiement   ModePaiement   `json:"modePaiement" binding:"required"`
	StatutPaiement StatutPaiement `json:"statutPaiement" binding:"required"`
	Justificatif   string         `json:"justificatif"`
	Notes          string         `json:"notes"`
}

type AjouterCategorieRequest struct {
	Nom    string        `json:"nom" binding:"required"`
	Module ModuleElevage `json:"module" binding:"required"`
	Icone  string        `json:"icone"`
}
