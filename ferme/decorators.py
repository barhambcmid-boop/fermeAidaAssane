"""Décorateurs de contrôle d'accès basés sur le rôle Firebase."""
from functools import wraps
from django.http import HttpResponseForbidden

ROLES_HIERARCHY = ["LECTEUR", "OPERATEUR_POULES", "OPERATEUR_BOVINS", "ADMIN", "SUPER_ADMIN"]


def require_role(*roles):
    """Autorise l'accès uniquement aux rôles listés."""
    def decorator(view_func):
        @wraps(view_func)
        def wrapper(request, *args, **kwargs):
            user = getattr(request, 'firebase_user', None)
            if not user or user.get('role') not in roles:
                return HttpResponseForbidden(
                    "<h2>Accès refusé</h2><p>Vous n'avez pas les droits nécessaires.</p>"
                    "<a href='/'>← Retour</a>"
                )
            return view_func(request, *args, **kwargs)
        return wrapper
    return decorator


def require_admin(view_func):
    return require_role('ADMIN', 'SUPER_ADMIN')(view_func)


def require_super_admin(view_func):
    return require_role('SUPER_ADMIN')(view_func)


def require_poules(view_func):
    return require_role('OPERATEUR_POULES', 'ADMIN', 'SUPER_ADMIN')(view_func)


def require_bovins(view_func):
    return require_role('OPERATEUR_BOVINS', 'ADMIN', 'SUPER_ADMIN')(view_func)
