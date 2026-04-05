#!/usr/bin/env bash
# ══════════════════════════════════════════════════════════════════
#  deploy.sh — Déploiement Ferme Aida Assane sur Cloud Run
# ══════════════════════════════════════════════════════════════════
set -e

PROJECT_ID="ferme-assane-aida"
REGION="us-east4"
SERVICE_API="ferme-api"
SERVICE_DJANGO="ferme-django"

echo "▶ Projet : $PROJECT_ID  |  Région : $REGION"

# ── 1. Authentification ──────────────────────────────────────────
gcloud config set project $PROJECT_ID

# ── 2. Activer les APIs nécessaires ─────────────────────────────
echo "▶ Activation des APIs Cloud..."
gcloud services enable run.googleapis.com \
  cloudbuild.googleapis.com \
  secretmanager.googleapis.com \
  --quiet

# ── 3. Déployer le Go API ────────────────────────────────────────
echo "▶ Déploiement Go API..."
gcloud run deploy $SERVICE_API \
  --source ./backend \
  --region $REGION \
  --platform managed \
  --allow-unauthenticated \
  --memory 256Mi \
  --cpu 1 \
  --min-instances 0 \
  --max-instances 3 \
  --quiet

API_URL=$(gcloud run services describe $SERVICE_API \
  --region $REGION --format "value(status.url)")
echo "✅ Go API URL : $API_URL"

# ── 4. Déployer Django ───────────────────────────────────────────
echo "▶ Déploiement Django..."
gcloud run deploy $SERVICE_DJANGO \
  --source . \
  --region $REGION \
  --platform managed \
  --allow-unauthenticated \
  --memory 512Mi \
  --cpu 1 \
  --min-instances 0 \
  --max-instances 3 \
  --set-env-vars "GO_API_URL=${API_URL}/api/v1,DEBUG=false,DJANGO_SECRET_KEY=$(python3 -c 'import secrets; print(secrets.token_hex(32))')" \
  --quiet

DJANGO_URL=$(gcloud run services describe $SERVICE_DJANGO \
  --region $REGION --format "value(status.url)")
echo "✅ Django URL : $DJANGO_URL"

# ── 5. Résumé ────────────────────────────────────────────────────
echo ""
echo "════════════════════════════════════════════════════════"
echo "  Déploiement terminé !"
echo "  Go API  : $API_URL"
echo "  Django  : $DJANGO_URL"
echo "  Login   : $DJANGO_URL/login/"
echo "════════════════════════════════════════════════════════"
