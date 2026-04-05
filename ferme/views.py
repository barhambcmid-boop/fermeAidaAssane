from django.shortcuts import render, redirect
from django.contrib import messages
from . import api_client as api


def _err(request, e):
    messages.error(request, f"Erreur API : {e.message}" if hasattr(e, 'message') else str(e))


def _t(request):
    """Token Firebase de la session."""
    return request.session.get('firebase_token', '')


# ── Tableau de bord ───────────────────────────────────────────────────────────

def dashboard(request):
    t = _t(request)
    try:
        lots = api.list_lots(actifs_only=True, token=t)
        vaches = api.list_vaches(actives_only=True, token=t)
        gestations = api.gestations_en_cours(token=t)
        soins = api.soins_a_venir(token=t)
        creances = api.creances_impayees(token=t)
    except api.APIError as e:
        lots, vaches, gestations, soins, creances = [], [], [], [], {}
        _err(request, e)

    total_creances = 0
    for cle in ("venteOeufs", "ventePoules", "venteLaits", "venteVaches"):
        for v in (creances.get(cle) or []):
            total_creances += v.get("montantTotal") or v.get("prixVente") or 0

    user = getattr(request, 'firebase_user', {})
    return render(request, "ferme/dashboard.html", {
        "nb_lots": len(lots),
        "nb_vaches": len(vaches),
        "nb_gestations": len(gestations),
        "nb_soins": len(soins),
        "total_creances": total_creances,
        "current_user": user,
    })


# ── Contacts ──────────────────────────────────────────────────────────────────

def contacts_list(request):
    t = _t(request)
    try:
        contacts = api.list_contacts(token=t)
    except api.APIError as e:
        contacts = []
        _err(request, e)
    return render(request, "ferme/contacts/list.html", {"contacts": contacts})


def contact_create(request):
    t = _t(request)
    if request.method == "POST":
        data = {
            "nom": request.POST["nom"],
            "type": request.POST["type"],
            "telephone": request.POST.get("telephone", ""),
            "localite": request.POST.get("localite", ""),
            "notes": request.POST.get("notes", ""),
        }
        try:
            api.create_contact(data, token=t)
            messages.success(request, "Contact ajouté avec succès.")
            return redirect("contacts_list")
        except api.APIError as e:
            _err(request, e)
    return render(request, "ferme/contacts/form.html", {"action": "Ajouter"})


# ── Module Poules ─────────────────────────────────────────────────────────────

def lots_list(request):
    t = _t(request)
    try:
        lots = api.list_lots(token=t)
    except api.APIError as e:
        lots = []
        _err(request, e)
    return render(request, "ferme/lots/list.html", {"lots": lots})


def lot_detail(request, id):
    t = _t(request)
    try:
        lot = api.get_lot(id, token=t)
        production = lot.get("productionOeufs_on_lot", [])
        ventes_oeufs = lot.get("venteOeufs_on_lot", [])
        ventes_poules = lot.get("ventePoules_on_lot", [])
        mortalites = lot.get("mortalitePoules_on_lot", [])
    except api.APIError as e:
        lot, production, ventes_oeufs, ventes_poules, mortalites = {}, [], [], [], []
        _err(request, e)
    return render(request, "ferme/lots/detail.html", {
        "lot": lot,
        "production": production,
        "ventes_oeufs": ventes_oeufs,
        "ventes_poules": ventes_poules,
        "mortalites": mortalites,
    })


def lot_create(request):
    t = _t(request)
    if request.method == "POST":
        data = {
            "nom": request.POST["nom"],
            "type": request.POST["type"],
            "nbInitial": int(request.POST["nbInitial"]),
            "race": request.POST.get("race", ""),
            "dateEntree": request.POST["dateEntree"],
            "notes": request.POST.get("notes", ""),
        }
        if request.POST.get("coutAcquisition"):
            data["coutAcquisition"] = float(request.POST["coutAcquisition"])
        try:
            api.create_lot(data, token=t)
            messages.success(request, "Lot créé avec succès.")
            return redirect("lots_list")
        except api.APIError as e:
            _err(request, e)
    return render(request, "ferme/lots/form.html", {"action": "Créer"})


def enregistrer_production(request):
    t = _t(request)
    if request.method == "POST":
        data = {
            "lotId": request.POST["lotId"],
            "dateProd": request.POST["dateProd"],
            "nbOeufs": int(request.POST["nbOeufs"]),
            "nbCasses": int(request.POST.get("nbCasses") or 0),
            "notes": request.POST.get("notes", ""),
        }
        try:
            api.enregistrer_production(data, token=t)
            messages.success(request, "Production enregistrée.")
            return redirect("lot_detail", id=data["lotId"])
        except api.APIError as e:
            _err(request, e)
    return redirect("lots_list")


def vendre_oeufs(request):
    t = _t(request)
    if request.method == "POST":
        data = {
            "dateVente": request.POST["dateVente"],
            "quantite": int(request.POST["quantite"]),
            "prixUnitaire": float(request.POST["prixUnitaire"]),
            "modePaiement": request.POST["modePaiement"],
            "statutPaiement": request.POST["statutPaiement"],
            "notes": request.POST.get("notes", ""),
        }
        if request.POST.get("lotId"):
            data["lotId"] = request.POST["lotId"]
        if request.POST.get("contactId"):
            data["contactId"] = request.POST["contactId"]
        try:
            api.vendre_oeufs(data, token=t)
            messages.success(request, "Vente d'œufs enregistrée.")
        except api.APIError as e:
            _err(request, e)
        return redirect("lots_list")
    try:
        lots = api.list_lots(actifs_only=True, token=t)
        contacts = api.list_contacts(token=t)
    except api.APIError as e:
        lots, contacts = [], []
        _err(request, e)
    return render(request, "ferme/lots/vente_oeufs.html", {
        "lots": lots, "contacts": contacts,
        "modes": ["ESPECES", "MOBILE_MONEY", "CREDIT", "AUTRE"],
        "statuts": ["PAYE", "EN_ATTENTE", "PARTIEL"],
    })


# ── Module Bovins ─────────────────────────────────────────────────────────────

def vaches_list(request):
    t = _t(request)
    try:
        vaches = api.list_vaches(token=t)
    except api.APIError as e:
        vaches = []
        _err(request, e)
    return render(request, "ferme/vaches/list.html", {"vaches": vaches})


def vache_detail(request, id):
    t = _t(request)
    try:
        vache = api.get_vache(id, token=t)
        traites = vache.get("traites_on_vache", [])
        gestations = vache.get("gestations_on_vache", [])
        soins = vache.get("soinVeterinaires_on_vache", [])
    except api.APIError as e:
        vache, traites, gestations, soins = {}, [], [], []
        _err(request, e)
    return render(request, "ferme/vaches/detail.html", {
        "vache": vache, "traites": traites,
        "gestations": gestations, "soins": soins,
    })


def vache_create(request):
    t = _t(request)
    if request.method == "POST":
        data = {
            "dateEntree": request.POST["dateEntree"],
            "nom": request.POST.get("nom", ""),
            "numeroTag": request.POST.get("numeroTag", ""),
            "race": request.POST.get("race", ""),
            "statut": request.POST.get("statut", "ACTIVE"),
            "notes": request.POST.get("notes", ""),
        }
        if request.POST.get("dateNaissance"):
            data["dateNaissance"] = request.POST["dateNaissance"]
        if request.POST.get("coutAcquisition"):
            data["coutAcquisition"] = float(request.POST["coutAcquisition"])
        try:
            api.create_vache(data, token=t)
            messages.success(request, "Vache ajoutée avec succès.")
            return redirect("vaches_list")
        except api.APIError as e:
            _err(request, e)
    return render(request, "ferme/vaches/form.html", {
        "statuts": ["ACTIVE", "TARIE", "GESTANTE"],
    })


def enregistrer_traite(request):
    t = _t(request)
    if request.method == "POST":
        data = {
            "vacheId": request.POST["vacheId"],
            "dateTraite": request.POST["dateTraite"],
            "session": request.POST["session"],
            "litres": float(request.POST["litres"]),
            "qualite": request.POST.get("qualite", "NORMALE"),
            "notes": request.POST.get("notes", ""),
        }
        try:
            api.enregistrer_traite(data, token=t)
            messages.success(request, "Traite enregistrée.")
            return redirect("vache_detail", id=data["vacheId"])
        except api.APIError as e:
            _err(request, e)
    return redirect("vaches_list")


def vendre_lait(request):
    t = _t(request)
    if request.method == "POST":
        data = {
            "dateVente": request.POST["dateVente"],
            "litres": float(request.POST["litres"]),
            "prixLitre": float(request.POST["prixLitre"]),
            "typeVente": request.POST["typeVente"],
            "modePaiement": request.POST["modePaiement"],
            "statutPaiement": request.POST["statutPaiement"],
            "notes": request.POST.get("notes", ""),
        }
        if request.POST.get("contactId"):
            data["contactId"] = request.POST["contactId"]
        try:
            api.vendre_lait(data, token=t)
            messages.success(request, "Vente de lait enregistrée.")
        except api.APIError as e:
            _err(request, e)
        return redirect("vaches_list")
    try:
        contacts = api.list_contacts(token=t)
    except api.APIError as e:
        contacts = []
        _err(request, e)
    return render(request, "ferme/vaches/vente_lait.html", {
        "contacts": contacts,
        "types_vente": ["LAIT_FRAIS", "LAIT_CAILLE", "BEURRE", "FROMAGE", "AUTRE"],
        "modes": ["ESPECES", "MOBILE_MONEY", "CREDIT", "AUTRE"],
        "statuts": ["PAYE", "EN_ATTENTE", "PARTIEL"],
    })


def gestations_view(request):
    t = _t(request)
    if request.method == "POST":
        data = {
            "vacheId": request.POST["vacheId"],
            "dateSaillie": request.POST["dateSaillie"],
            "typeSaillie": request.POST["typeSaillie"],
            "dateVelagePrev": request.POST.get("dateVelagePrev", ""),
        }
        try:
            api.enregistrer_gestation(data, token=t)
            messages.success(request, "Gestation enregistrée.")
        except api.APIError as e:
            _err(request, e)
        return redirect("gestations")
    try:
        gestations = api.gestations_en_cours(token=t)
        vaches = api.list_vaches(actives_only=True, token=t)
    except api.APIError as e:
        gestations, vaches = [], []
        _err(request, e)
    return render(request, "ferme/vaches/gestations.html", {
        "gestations": gestations, "vaches": vaches,
        "types_saillie": ["NATURELLE", "INSEMINATION_ARTIFICIELLE"],
    })


def soins_view(request):
    t = _t(request)
    if request.method == "POST":
        data = {
            "vacheId": request.POST["vacheId"],
            "dateSoin": request.POST["dateSoin"],
            "typeSoin": request.POST["typeSoin"],
            "description": request.POST.get("description", ""),
            "veterinaire": request.POST.get("veterinaire", ""),
            "cout": float(request.POST.get("cout") or 0),
            "prochainRdv": request.POST.get("prochainRdv", ""),
        }
        try:
            api.ajouter_soin(data, token=t)
            messages.success(request, "Soin enregistré.")
        except api.APIError as e:
            _err(request, e)
        return redirect("soins")
    try:
        soins = api.soins_a_venir(token=t)
        vaches = api.list_vaches(actives_only=True, token=t)
    except api.APIError as e:
        soins, vaches = [], []
        _err(request, e)
    return render(request, "ferme/vaches/soins.html", {
        "soins": soins, "vaches": vaches,
        "types_soin": ["VACCINATION", "TRAITEMENT", "EXAMEN", "INSEMINATION", "AUTRE"],
    })


def depenses_view(request):
    t = _t(request)
    module = request.GET.get("module", "COMMUN")
    if request.method == "POST":
        data = {
            "dateDepense": request.POST["dateDepense"],
            "categorieId": request.POST["categorieId"],
            "module": request.POST["module"],
            "montant": float(request.POST["montant"]),
            "description": request.POST.get("description", ""),
            "modePaiement": request.POST["modePaiement"],
            "statutPaiement": request.POST["statutPaiement"],
        }
        if request.POST.get("lotId"):
            data["lotId"] = request.POST["lotId"]
        if request.POST.get("vacheId"):
            data["vacheId"] = request.POST["vacheId"]
        try:
            api.create_depense(data, token=t)
            messages.success(request, "Dépense enregistrée.")
        except api.APIError as e:
            _err(request, e)
        return redirect("depenses")
    try:
        depenses = api.list_depenses_module(module, token=t)
    except api.APIError as e:
        depenses = []
        _err(request, e)
    return render(request, "ferme/depenses/list.html", {
        "depenses": depenses,
        "module_actif": module,
        "modules": ["POULES", "BOVINS", "COMMUN"],
    })


def stats_view(request):
    t = _t(request)
    try:
        prod_vaches = api.production_par_vache(token=t)
        velages = api.velages_a_venir(token=t)
        creances = api.creances_impayees(token=t)
    except api.APIError as e:
        prod_vaches, velages, creances = [], [], {}
        _err(request, e)
    return render(request, "ferme/stats.html", {
        "prod_vaches": prod_vaches,
        "velages": velages,
        "creances": creances,
    })
