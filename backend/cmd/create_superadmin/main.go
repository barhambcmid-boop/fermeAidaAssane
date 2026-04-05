package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	firebase "firebase.google.com/go/v4"
	firebaseauth "firebase.google.com/go/v4/auth"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/option"
	goauth2 "golang.org/x/oauth2"
)

const (
	email       = "barhambcmid@gmail.com"
	password    = "B@rh@m@-75!"
	displayName = "Super Admin"
	role        = "SUPER_ADMIN"

	projectID   = "ferme-assane-aida"
	location    = "us-east4"
	serviceID   = "fermeaidaassane"
	connectorID = "ferme"
	dcBaseURL   = "https://firebasedataconnect.googleapis.com/v1beta/projects/" +
		projectID + "/locations/" + location +
		"/services/" + serviceID +
		"/connectors/" + connectorID
)

func main() {
	ctx := context.Background()

	credFile := os.Getenv("GOOGLE_APPLICATION_CREDENTIALS")
	if credFile == "" {
		log.Fatal("GOOGLE_APPLICATION_CREDENTIALS non défini")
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
	existing, err := authClient.GetUserByEmail(ctx, email)
	if err != nil {
		// Utilisateur inexistant → on le crée
		params := (&firebaseauth.UserToCreate{}).
			Email(email).
			Password(password).
			DisplayName(displayName).
			EmailVerified(true)
		created, err := authClient.CreateUser(ctx, params)
		if err != nil {
			log.Fatalf("création utilisateur: %v", err)
		}
		uid = created.UID
		fmt.Printf("✅ Utilisateur créé : %s (uid=%s)\n", email, uid)
	} else {
		uid = existing.UID
		fmt.Printf("ℹ️  Utilisateur existant : %s (uid=%s)\n", email, uid)
		// Met à jour le mot de passe
		params := (&firebaseauth.UserToUpdate{}).Password(password)
		if _, err := authClient.UpdateUser(ctx, uid, params); err != nil {
			log.Printf("⚠️  Impossible de mettre à jour le mot de passe: %v", err)
		} else {
			fmt.Println("🔑 Mot de passe mis à jour.")
		}
	}

	// ── 3. Définit les custom claims ─────────────────────────────────────────
	claims := map[string]any{
		"role":  role,
		"actif": true,
	}
	if err := authClient.SetCustomUserClaims(ctx, uid, claims); err != nil {
		log.Fatalf("custom claims: %v", err)
	}
	fmt.Printf("✅ Custom claims définis : role=%s, actif=true\n", role)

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
		// Crée le profil
		mutBody, _ := json.Marshal(map[string]any{
			"operationName": "CreerProfilUtilisateur",
			"variables": map[string]any{
				"uid":       uid,
				"email":     email,
				"nom":       displayName,
				"role":      role,
				"createdBy": uid,
			},
		})
		result := dcCall(httpClient, "executeMutation", mutBody)
		fmt.Printf("✅ Profil créé en base : %v\n", result)
	} else {
		fmt.Println("ℹ️  Profil déjà existant en base.")
	}

	fmt.Println()
	fmt.Println("════════════════════════════════════════")
	fmt.Println("  Super Admin prêt à l'emploi !")
	fmt.Printf("  Email    : %s\n", email)
	fmt.Printf("  Password : %s\n", password)
	fmt.Printf("  Rôle     : %s\n", role)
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
		Data   map[string]any `json:"data"`
		Errors []struct{ Message string } `json:"errors"`
	}
	json.Unmarshal(raw, &result)
	if len(result.Errors) > 0 {
		log.Fatalf("GraphQL error: %s", result.Errors[0].Message)
	}
	return result.Data
}
