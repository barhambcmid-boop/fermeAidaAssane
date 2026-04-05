"""
Client HTTP vers l'API Go backend.
Toutes les fonctions acceptent un token Firebase pour l'authentification.
"""
import urllib.request
import urllib.error
import json
from django.conf import settings

BASE = settings.GO_API_URL


def _request(method: str, path: str, data: dict | None = None, token: str = "") -> dict:
    url = f"{BASE}{path}"
    body = json.dumps(data).encode() if data else None
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = f"Bearer {token}"
    req = urllib.request.Request(url, data=body, method=method, headers=headers)
    try:
        with urllib.request.urlopen(req, timeout=10) as resp:
            return json.loads(resp.read())
    except urllib.error.HTTPError as e:
        error_body = json.loads(e.read())
        raise APIError(e.code, error_body.get("error", str(e)))
    except urllib.error.URLError as e:
        raise APIError(503, f"API Go inaccessible : {e.reason}")


class APIError(Exception):
    def __init__(self, status: int, message: str):
        self.status = status
        self.message = message
        super().__init__(message)


# ── Contacts ──────────────────────────────────────────────────────────────────

def list_contacts(token=""):
    return _request("GET", "/contacts", token=token).get("contacts", [])

def create_contact(data: dict, token=""):
    return _request("POST", "/contacts", data, token=token)

def update_contact(id: str, data: dict, token=""):
    return _request("PATCH", f"/contacts/{id}", data, token=token)


# ── Lots ──────────────────────────────────────────────────────────────────────

def list_lots(actifs_only=False, token=""):
    path = "/lots?actifs=true" if actifs_only else "/lots"
    return _request("GET", path, token=token).get("lots", [])

def get_lot(id: str, token=""):
    return _request("GET", f"/lots/{id}", token=token).get("lot", {})

def create_lot(data: dict, token=""):
    return _request("POST", "/lots", data, token=token)

def update_effectif_lot(id: str, nb_actuel: int, token=""):
    return _request("PATCH", f"/lots/{id}/effectif", {"nbActuel": nb_actuel}, token=token)

def changer_statut_lot(id: str, statut: str, token=""):
    return _request("PATCH", f"/lots/{id}/statut", {"statut": statut}, token=token)

def enregistrer_production(data: dict, token=""):
    return _request("POST", "/lots/production", data, token=token)

def production_oeufs_par_lot(lot_id: str, token=""):
    return _request("GET", f"/lots/{lot_id}/production", token=token).get("productionOeufs", [])

def production_periode(debut: str, fin: str, token=""):
    return _request("GET", f"/oeufs/production?debut={debut}&fin={fin}", token=token).get("productionOeufs", [])

def ventes_oeufs(debut="", fin="", token=""):
    params = f"?debut={debut}&fin={fin}" if debut and fin else ""
    return _request("GET", f"/oeufs/ventes{params}", token=token).get("venteOeufs", [])

def vendre_oeufs(data: dict, token=""):
    return _request("POST", "/oeufs/ventes", data, token=token)

def vendre_poules(data: dict, token=""):
    return _request("POST", "/poules/ventes", data, token=token)

def creances_impayees(token=""):
    return _request("GET", "/ventes/impayees", token=token)


# ── Vaches ────────────────────────────────────────────────────────────────────

def list_vaches(actives_only=False, token=""):
    path = "/vaches?actives=true" if actives_only else "/vaches"
    return _request("GET", path, token=token).get("vaches", [])

def get_vache(id: str, token=""):
    return _request("GET", f"/vaches/{id}", token=token).get("vache", {})

def create_vache(data: dict, token=""):
    return _request("POST", "/vaches", data, token=token)

def changer_statut_vache(id: str, statut: str, token=""):
    return _request("PATCH", f"/vaches/{id}/statut", {"statut": statut}, token=token)

def enregistrer_traite(data: dict, token=""):
    return _request("POST", "/traites", data, token=token)

def traites_periode(debut: str, fin: str, token=""):
    return _request("GET", f"/traites?debut={debut}&fin={fin}", token=token).get("traites", [])

def vendre_lait(data: dict, token=""):
    return _request("POST", "/lait/ventes", data, token=token)

def gestations_en_cours(token=""):
    return _request("GET", "/gestations", token=token).get("gestations", [])

def enregistrer_gestation(data: dict, token=""):
    return _request("POST", "/gestations", data, token=token)

def enregistrer_velage(id: str, data: dict, token=""):
    return _request("PATCH", f"/gestations/{id}/velage", data, token=token)

def soins_a_venir(token=""):
    return _request("GET", "/soins", token=token).get("soinVeterinaires", [])

def ajouter_soin(data: dict, token=""):
    return _request("POST", "/soins", data, token=token)

def production_par_vache(token=""):
    return _request("GET", "/stats/production-par-vache", token=token).get("vueProductionVaches", [])

def velages_a_venir(token=""):
    return _request("GET", "/stats/velages-a-venir", token=token).get("vueGestationEnCourss", [])


# ── Dépenses ──────────────────────────────────────────────────────────────────

def list_depenses_module(module: str, token=""):
    return _request("GET", f"/depenses?module={module}", token=token).get("depenses", [])

def list_depenses_periode(debut: str, fin: str, token=""):
    return _request("GET", f"/depenses?debut={debut}&fin={fin}", token=token).get("depenses", [])

def create_depense(data: dict, token=""):
    return _request("POST", "/depenses", data, token=token)

def delete_depense(id: str, token=""):
    return _request("DELETE", f"/depenses/{id}", token=token)

def create_categorie(data: dict, token=""):
    return _request("POST", "/categories", data, token=token)
