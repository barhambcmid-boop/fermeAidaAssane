from django.urls import path
from . import views
from . import views_auth

urlpatterns = [
    # Auth
    path('login/', views_auth.login_view, name='login'),
    path('logout/', views_auth.logout_view, name='logout'),
    path('auth/firebase-callback/', views_auth.firebase_callback, name='firebase_callback'),
    path('admin/users/', views_auth.admin_users, name='admin_users'),

    path('', views.dashboard, name='dashboard'),

    # Contacts
    path('contacts/', views.contacts_list, name='contacts_list'),
    path('contacts/nouveau/', views.contact_create, name='contact_create'),

    # Lots / Poules
    path('lots/', views.lots_list, name='lots_list'),
    path('lots/nouveau/', views.lot_create, name='lot_create'),
    path('lots/<str:id>/', views.lot_detail, name='lot_detail'),
    path('lots/production/enregistrer/', views.enregistrer_production, name='enregistrer_production'),
    path('oeufs/vendre/', views.vendre_oeufs, name='vendre_oeufs'),

    # Vaches / Bovins
    path('vaches/', views.vaches_list, name='vaches_list'),
    path('vaches/nouvelle/', views.vache_create, name='vache_create'),
    path('vaches/<str:id>/', views.vache_detail, name='vache_detail'),
    path('traites/enregistrer/', views.enregistrer_traite, name='enregistrer_traite'),
    path('lait/vendre/', views.vendre_lait, name='vendre_lait'),
    path('gestations/', views.gestations_view, name='gestations'),
    path('soins/', views.soins_view, name='soins'),

    # Dépenses
    path('depenses/', views.depenses_view, name='depenses'),

    # Stats
    path('stats/', views.stats_view, name='stats'),
]
