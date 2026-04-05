package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	firebase "firebase.google.com/go/v4"
	firebaseauth "firebase.google.com/go/v4/auth"
	goauth2 "golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/option"
)

const (
	projectID   = "ferme-assane-aida"
	location    = "us-east4"
	serviceID   = "fermeaidaassane"
	connectorID = "ferme"
	dcBaseURL   = "https://firebasedataconnect.googleapis.com/v1beta/projects/" +
		projectID + "/locations/" + location +
		"/services/" + serviceID +
		"/connectors/" + connectorID
)

var validRoles = map[string]bool{
	"SUPER_ADMIN":       true,
	"ADMIN":             true,
	"OPERATEUR_POULES":  true,
	"OPERATEUR_BOVINS":  true,
	"LECTEUR":           true,
}

func main() {
	// ── Flags ────────────────────────────────────────────────────────────────
	emailFlag       := flag.String("email", "", "Email de l'utilisateur (obligatoire)")
	nomFlag         := flag.String("nom", "", "Nom complet (obligatoire)")
	passwordFlag    := flag.String("password", "", "Mot de passe (obligatoire, min 6 caractères)")
	roleFlag        := flag.String("role", "LECTEUR", "Rôle : SUPER_ADMIN | ADMIN | OPERATEUR_POULES | OPERATEUR_BOVINS | LECTEUR")
	actifFlag       := flag.Bool("actif", true, "Compte actif dès la création")
	flag.Parse()

	// ── Validation ───────────────────────────────────────────────────────────
	if *emailFlag == "" || *nomFlag == "" || *passwordFlag == "" {
		flag.Usage()
		log.Fatal("\n❌  email, nom et password sont obligatoires")
	}
	if !validRoles[*roleFlag] {
		log.Fatalf("❌  Rôle invalide : %q\nRôles valides : SUPER_ADMIN, ADMIN, OPERATEUR_POULES, OPERATEUR_BOVINS, LECTEUR", *roleFlag)
	}

	ctx := context.Background()

	credFile := os.Getenv("GOOGLE_APPLICATION_CREDENTIALS")
	if credFile == "" {
		log.Fatal("❌  GOOGLE_APPLICATION_CREDENTIALS non défini")
	}

	// ── 1. Initialise Firebase Admin ─────────────────────────────────────────
	app, err := firebase.NewApp(ctx, nil, option.WithCredentialsFile(credFile))
	if err != nil {
		log.Fatalf("firebase app: %v", err)
	}
	authClient, err := app.Auth(ctx)
	if err != nil {
		log.Fatalf("firebase auth: %v", err)
	}

	// ── 2. Crée ou récupère l'utilisateur Firebase Auth ───────────────────────
	var uid string
	existing, err := authClient.GetUserByEmail(ctx, *emailFlag)
	if err != nil {
		// Utilisateur inexistant → on le crée
		params := (&firebaseauth.UserToCreate{}).
			Email(*emailFlag).
			Password(*passwordFlag).
			DisplayName(*nomFlag).
			EmailVerified(false)
		created, err := authClient.CreateUser(ctx, params)
		if err != nil {
			log.Fatalf("création utilisateur: %v", err)
		}
		uid = created.UID
		fmt.Printf("✅ Utilisateur créé : %s (uid=%s)\n", *emailFlag, uid)
	} else {
		uid = existing.UID
		fmt.Printf("ℹ️  Utilisateur existant : %s (uid=%s)\n", *emailFlag, uid)
		// Met à jour le mot de passe et le displayName
		params := (&firebaseauth.UserToUpdate{}).
			Password(*passwordFlag).
			DisplayName(*nomFlag)
		if _, err := authClient.UpdateUser(ctx, uid, params); err != nil {
			log.Printf("⚠️  Impossible de mettre à jour : %v", err)
		} else {
			fmt.Println("🔑 Mot de passe et nom mis à jour.")
		}
	}

	// ── 3. Définit les custom claims ─────────────────────────────────────────
	claims := map[string]any{
		"role":  *roleFlag,
		"actif": *actifFlag,
	}
	if err := authClient.SetCustomUserClaims(ctx, uid, claims); err != nil {
		log.Fatalf("custom claims: %v", err)
	}
	fmt.Printf("✅ Custom claims définis : role=%s, actif=%v\n", *roleFlag, *actifFlag)

	// ── 4. Crée le profil en base via Data Connect ────────────────────────────
	creds, err := google.FindDefaultCredentials(ctx, "https://www.googleapis.com/auth/cloud-platform")
	if err != nil {
		log.Fatalf("ADC: %v", err)
	}
	httpClient := goauth2.NewClient(ctx, creds.TokenSource)

	// Vérifie si le profil existe déjà
	queryBody, _ := json.Marshal(map[string]any{
		"operationName": "GetUtilisateurByUid",
		"variables":     map[string]any{"uid": uid},
	})
	resp := dcCall(httpClient, "executeQuery", queryBody)
	profils, _ := resp["utilisateurProfils"].([]any)

	if len(profils) == 0 {
		mutBody, _ := json.Marshal(map[string]any{
			"operationName": "CreerProfilUtilisateur",
			"variables": map[string]any{
				"uid":       uid,
				"email":     *emailFlag,
				"nom":       *nomFlag,
				"role":      *roleFlag,
				"createdBy": uid,
			},
		})
		result := dcCall(httpClient, "executeMutation", mutBody)
		fmt.Printf("✅ Profil créé en base : %v\n", result)
	} else {
		fmt.Println("ℹ️  Profil déjà existant en base.")
	}

	// ── Résumé ────────────────────────────────────────────────────────────────
	fmt.Println()
	fmt.Println("════════════════════════════════════════")
	fmt.Println("  Utilisateur prêt !")
	fmt.Printf("  Email    : %s\n", *emailFlag)
	fmt.Printf("  Nom      : %s\n", *nomFlag)
	fmt.Printf("  Password : %s\n", *passwordFlag)
	fmt.Printf("  Rôle     : %s\n", *roleFlag)
	fmt.Printf("  Actif    : %v\n", *actifFlag)
	fmt.Printf("  UID      : %s\n", uid)
	fmt.Println("  URL      : http://localhost:8000/login/")
	fmt.Println("════════════════════════════════════════")
}

func dcCall(client *http.Client, action string, body []byte) map[string]any {
	url := fmt.Sprintf("%s:%s", dcBaseURL, action)
	req, _ := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		log.Fatalf("Data Connect %s: %v", action, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != 200 {
		log.Fatalf("Data Connect erreur %d: %s", resp.StatusCode, raw)
	}

	var result struct {
		Data   map[string]any         `json:"data"`
		Errors []struct{ Message string } `json:"errors"`
	}
	json.Unmarshal(raw, &result)
	if len(result.Errors) > 0 {
		log.Fatalf("GraphQL error: %s", result.Errors[0].Message)
	}
	return result.Data
}
