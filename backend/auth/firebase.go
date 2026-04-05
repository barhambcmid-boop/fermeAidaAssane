package auth

import (
	"context"
	"fmt"
	"os"

	firebase "firebase.google.com/go/v4"
	firebaseauth "firebase.google.com/go/v4/auth"
	"google.golang.org/api/option"
)

var authClient *firebaseauth.Client

// Init initialise le Firebase Admin SDK.
func Init(ctx context.Context) error {
	credFile := os.Getenv("GOOGLE_APPLICATION_CREDENTIALS")
	if credFile == "" {
		return fmt.Errorf("GOOGLE_APPLICATION_CREDENTIALS non défini")
	}
	app, err := firebase.NewApp(ctx, nil, option.WithCredentialsFile(credFile))
	if err != nil {
		return fmt.Errorf("firebase app: %w", err)
	}
	authClient, err = app.Auth(ctx)
	if err != nil {
		return fmt.Errorf("firebase auth: %w", err)
	}
	return nil
}

// VerifyToken vérifie un ID token Firebase et retourne les claims.
func VerifyToken(ctx context.Context, idToken string) (*firebaseauth.Token, error) {
	return authClient.VerifyIDToken(ctx, idToken)
}

// CreateUser crée un utilisateur Firebase Auth.
func CreateUser(ctx context.Context, email, password, displayName string) (*firebaseauth.UserRecord, error) {
	params := (&firebaseauth.UserToCreate{}).
		Email(email).
		Password(password).
		DisplayName(displayName).
		EmailVerified(false)
	return authClient.CreateUser(ctx, params)
}

// SetCustomClaims définit les custom claims (rôle) d'un utilisateur.
func SetCustomClaims(ctx context.Context, uid string, claims map[string]any) error {
	return authClient.SetCustomUserClaims(ctx, uid, claims)
}

// DeleteUser supprime un utilisateur Firebase Auth.
func DeleteUser(ctx context.Context, uid string) error {
	return authClient.DeleteUser(ctx, uid)
}

// GetUserByEmail récupère un utilisateur Firebase par email.
func GetUserByEmail(ctx context.Context, email string) (*firebaseauth.UserRecord, error) {
	return authClient.GetUserByEmail(ctx, email)
}

// GeneratePasswordResetLink génère un lien de réinitialisation de mot de passe.
func GeneratePasswordResetLink(ctx context.Context, email string) (string, error) {
	return authClient.PasswordResetLink(ctx, email)
}
