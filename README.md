# 🎯 Valorant-API Project

![Go](https://img.shields.io/badge/Go-1.25+-00ADD8?logo=go&logoColor=white)
![Supabase](https://img.shields.io/badge/Supabase-PostgreSQL-3ECF8E?logo=supabase&logoColor=white)
![GORM](https://img.shields.io/badge/GORM-ORM-1f6feb)
![Render](https://img.shields.io/badge/Deploy-Render-46E3B7?logo=render&logoColor=black)
![License](https://img.shields.io/badge/License-Educational-blue)

Application web Go connectée à l’API officielle de Valorant, avec authentification sécurisée, gestion de favoris persistée en base et rendu dynamique côté serveur.

## ✨ Fonctionnalités principales

- Authentification utilisateur (inscription/connexion/déconnexion)
- Hachage des mots de passe avec `bcrypt`
- Gestion des sessions via cookies HTTP
- Système de favoris en base de données (relation 1-N : `User` → `Favorites`)
- Affichage dynamique des agents, maps et armes via l’API Valorant
- Profil utilisateur enrichi (rang compétitif + favoris)
- Templates HTML + assets statiques (CSS, images, polices)

## 🧱 Stack technique

- **Backend :** Go (`net/http`, `html/template`)
- **Base de données :** Supabase (PostgreSQL)
- **ORM :** GORM (`gorm.io/gorm`, `gorm.io/driver/postgres`)
- **Sécurité :** `golang.org/x/crypto/bcrypt`
- **Config :** variables d’environnement + `godotenv`
- **API externe :** Valorant API (valorant-api.com)
- **Déploiement :** Render

## 📁 Arborescence du projet

```text
Valorant-API/
├── main.go
├── database.go
├── handlers.go
├── structs.go          # modèles de données (équivalent de models.go)
├── go.mod
├── README.md
├── static/
│   ├── style.css
│   ├── fonts/
│   └── images/
└── templates/
	├── home.html
	├── login.html
	├── register.html
	├── profile.html
	├── agents.html
	├── agent_detail.html
	├── maps.html
	├── weapons.html
	├── weapon_detail.html
	└── navbar.html
```

## 🚀 Installation locale

### 1) Cloner le dépôt

```bash
git clone <URL_DU_REPO>
cd Valorant-API
```

### 2) Configurer le fichier `.env`

Créer un fichier `.env` à la racine du projet :

```env
DB_URL=postgres://USER:PASSWORD@HOST:6543/postgres?sslmode=require
PORT=8080
```

> `DB_URL` est obligatoire (utilisé dans `database.go`).

### 3) Lancer l’application

```bash
go run .
```

Puis ouvrir : `http://localhost:8080`

## 🔐 Sécurité & Optimisation

### Variables d’environnement

- Les secrets et informations sensibles (URL PostgreSQL, port serveur) ne sont pas hardcodés.
- La configuration passe par `.env`/variables système pour faciliter la sécurité entre local et production.

### Hachage des mots de passe (`bcrypt`)

- Les mots de passe sont hachés avant stockage.
- Vérification à la connexion via comparaison sécurisée hash ↔ mot de passe.
- Aucun mot de passe en clair n’est persisté en base.

### Auto-migration GORM

- `AutoMigrate` synchronise automatiquement les schémas `User` et `Favorite`.
- Permet d’assurer la cohérence structurelle de la base lors des évolutions du projet.

### Port `6543` et connection pooling (Supabase)

- L’URL PostgreSQL est configurée pour utiliser le pooler Supabase sur le port `6543`.
- Ce mode améliore la stabilité des connexions et la montée en charge (surtout en hébergement type Render).
- Recommandé pour limiter les ouvertures/fermetures excessives de connexions côté application.

## 🙌 Crédits

- Projet réalisé dans le cadre d’un projet de fin d’année Ynov.
- Données de jeu fournies par la [Valorant API](https://valorant-api.com/).
- Backend développé en Go avec GORM + Supabase, déployable sur Render.
