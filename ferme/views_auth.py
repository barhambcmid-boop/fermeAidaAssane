"""Vues d'authentification Firebase."""
import json
import urllib.request
import urllib.error
from django.shortcuts import render, redirect
from django.conf import settings
from django.views.decorators.csrf import ensure_csrf_cookie
from . import api_client as api


@ensure_csrf_cookie
def login_view(request):
    """Page de connexion avec Firebase Auth JS."""
    if request.session.get('firebase_token'):
        return redirect('dashboard')

    error = request.GET.get('error', '')
    next_url = request.GET.get('next', '/')
    return render(request, 'ferme/auth/login.html', {
        'firebase_config': json.dumps(settings.FIREBASE_CONFIG),
        'next': next_url,
        'error': error,
    })


def firebase_callback(request):
    """Reçoit le token Firebase depuis le JS et l'enregistre en session."""
    if request.method != 'POST':
        return redirect('login')

    try:
        body = json.loads(request.body)
        token = body.get('token')
        if not token:
            return redirect('/login/?error=token_manquant')
    except Exception:
        return redirect('/login/?error=invalid_request')

    # Vérifie le token via Go API
    req = urllib.request.Request(
        f"{settings.GO_API_URL}/auth/me",
        headers={"Authorization": f"Bearer {token}"},
    )
    try:
        with urllib.request.urlopen(req, timeout=5) as resp:
            data = json.loads(resp.read())
            profils = data.get("utilisateurProfils", [])
            user = profils[0] if profils else None
    except urllib.error.HTTPError as e:
        if e.code == 401:
            return _json_error('token_invalide', 401)
        if e.code == 403:
            return _json_error('compte_desactive', 403)
        return _json_error('erreur_serveur', 500)
    except Exception:
        # Premier login possible : profil pas encore créé
        user = None

    if user and not user.get('actif', True):
        return _json_error('compte_desactive', 403)

    request.session['firebase_token'] = token
    if user:
        request.session['firebase_user'] = user

    from django.http import JsonResponse
    return JsonResponse({'ok': True, 'role': user.get('role', 'LECTEUR') if user else 'NOUVEAU'})


def logout_view(request):
    request.session.flush()
    return redirect('login')


def _json_error(code, status):
    from django.http import JsonResponse
    return JsonResponse({'error': code}, status=status)


# ── Admin : gestion des utilisateurs ─────────────────────────────────────────

def admin_users(request):
    """Liste + création d'utilisateurs (SUPER_ADMIN uniquement)."""
    user = getattr(request, 'firebase_user', {})
    if user.get('role') != 'SUPER_ADMIN':
        from django.http import HttpResponseForbidden
        return HttpResponseForbidden("<h2>Accès réservé au Super Admin</h2><a href='/'>← Retour</a>")

    token = request.session.get('firebase_token', '')
    error = None
    success = None

    if request.method == 'POST':
        action = request.POST.get('action')

        if action == 'create':
            payload = json.dumps({
                'email': request.POST['email'],
                'nom': request.POST['nom'],
                'role': request.POST['role'],
            }).encode()
            req = urllib.request.Request(
                f"{settings.GO_API_URL}/admin/users",
                data=payload,
                method='POST',
                headers={
                    'Content-Type': 'application/json',
                    'Authorization': f'Bearer {token}',
                },
            )
            try:
                with urllib.request.urlopen(req, timeout=10) as resp:
                    result = json.loads(resp.read())
                    success = f"Utilisateur créé. Lien de réinitialisation : {result.get('resetLink', '')}"
            except urllib.error.HTTPError as e:
                error = json.loads(e.read()).get('error', str(e))

        elif action == 'toggle':
            user_id = request.POST['userId']
            uid = request.POST['uid']
            actif = request.POST.get('actif') == 'true'
            payload = json.dumps({'actif': actif, 'uid': uid}).encode()
            req = urllib.request.Request(
                f"{settings.GO_API_URL}/admin/users/{user_id}/toggle",
                data=payload,
                method='PATCH',
                headers={
                    'Content-Type': 'application/json',
                    'Authorization': f'Bearer {token}',
                },
            )
            try:
                with urllib.request.urlopen(req, timeout=10):
                    success = "Statut mis à jour."
            except urllib.error.HTTPError as e:
                error = json.loads(e.read()).get('error', str(e))

        elif action == 'role':
            user_id = request.POST['userId']
            uid = request.POST['uid']
            role = request.POST['role']
            payload = json.dumps({'role': role, 'uid': uid}).encode()
            req = urllib.request.Request(
                f"{settings.GO_API_URL}/admin/users/{user_id}/role",
                data=payload,
                method='PATCH',
                headers={
                    'Content-Type': 'application/json',
                    'Authorization': f'Bearer {token}',
                },
            )
            try:
                with urllib.request.urlopen(req, timeout=10):
                    success = "Rôle mis à jour."
            except urllib.error.HTTPError as e:
                error = json.loads(e.read()).get('error', str(e))

    # Récupère la liste des utilisateurs
    req = urllib.request.Request(
        f"{settings.GO_API_URL}/admin/users",
        headers={'Authorization': f'Bearer {token}'},
    )
    try:
        with urllib.request.urlopen(req, timeout=10) as resp:
            data = json.loads(resp.read())
            users = data.get('utilisateurProfils', [])
    except Exception as e:
        users = []
        error = str(e)

    return render(request, 'ferme/auth/users.html', {
        'users': users,
        'error': error,
        'success': success,
        'roles': ['SUPER_ADMIN', 'ADMIN', 'OPERATEUR_POULES', 'OPERATEUR_BOVINS', 'LECTEUR'],
    })
