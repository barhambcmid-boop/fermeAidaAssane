"""
Middleware Django : vérifie le token Firebase stocké en session.
Redirige vers /login/ si absent ou expiré.
"""
import json
import urllib.request
import urllib.error
from django.conf import settings
from django.shortcuts import redirect


EXEMPT_PATHS = ('/login/', '/login', '/auth/firebase-callback/', '/static/')


class FirebaseAuthMiddleware:
    def __init__(self, get_response):
        self.get_response = get_response

    def __call__(self, request):
        # Chemins exemptés (login, static)
        path = request.path
        if any(path.startswith(p) for p in EXEMPT_PATHS):
            return self.get_response(request)

        token = request.session.get('firebase_token')
        if not token:
            return redirect(f'/login/?next={path}')

        # Vérifie le token en appelant Go API /auth/me
        user = _verify_token(token)
        if not user:
            request.session.flush()
            return redirect(f'/login/?next={path}')

        if not user.get('actif', True):
            request.session.flush()
            return redirect('/login/?error=compte_desactive')

        request.firebase_user = user
        return self.get_response(request)


def _verify_token(token: str) -> dict | None:
    url = f"{settings.GO_API_URL}/auth/me"
    req = urllib.request.Request(
        url,
        headers={"Authorization": f"Bearer {token}"},
    )
    try:
        with urllib.request.urlopen(req, timeout=5) as resp:
            data = json.loads(resp.read())
            profils = data.get("utilisateurProfils", [])
            return profils[0] if profils else {"uid": "unknown", "role": "LECTEUR", "actif": True}
    except Exception:
        return None
