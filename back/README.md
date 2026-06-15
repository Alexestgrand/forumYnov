# Backend Go — Guide pour le coéquipier

Ce dossier contient le serveur HTTP Go du forum. Le front (templates/CSS) se trouve dans `../front/`.

## État actuel

Un **serveur stub** est présent dans `cmd/server/main.go` :
- sert les fichiers statiques (`/static/`, `/uploads/`)
- affiche la page d'accueil, login et inscription en lecture seule
- renvoie `503` sur les routes métier non encore implémentées

Remplace progressivement ce stub par la logique complète.

## Structure recommandée

```
back/
├── cmd/server/main.go       # point d'entrée, routes, démarrage
├── internal/
│   ├── db/                  # connexion SQLite, migrations, requêtes
│   ├── handlers/            # handlers HTTP (auth, posts, comments…)
│   ├── auth/                # bcrypt, sessions, cookies
│   ├── middleware/          # auth obligatoire, logging
│   └── models/              # structs métier
└── go.mod
```

## Bibliothèques autorisées

- SQLite : `modernc.org/sqlite` ou `github.com/mattn/go-sqlite3`
- Mots de passe : `golang.org/x/crypto/bcrypt`
- UUID : `github.com/google/uuid`

## Variables d'environnement

Lire depuis l'environnement (déjà configurées dans Docker) :

| Variable | Usage |
|----------|-------|
| `PORT` | Port d'écoute |
| `DB_PATH` | Fichier SQLite |
| `TEMPLATES_PATH` | Chemin vers `front/templates` |
| `STATIC_PATH` | Chemin vers `front/static` |

## Contrat avec le front

Voir [../front/CONTRACT.md](../front/CONTRACT.md) pour :
- la liste complète des routes HTTP
- les structures de données attendues par chaque template
- les filtres et le format des formulaires

## Checklist fonctionnelle

- [ ] Schéma SQLite (users, sessions, posts, comments, categories, likes)
- [ ] Inscription (email unique, mot de passe hashé bcrypt)
- [ ] Connexion / déconnexion (cookie session avec expiration, 1 session/user)
- [ ] CRUD posts (avec catégories multiples et image)
- [ ] CRUD commentaires
- [ ] Like / dislike (posts et commentaires)
- [ ] Filtrage : catégorie, mes posts, posts likés
- [ ] Protection des routes (guest vs user)
- [ ] Pages d'erreur 404 et 500 via templates
- [ ] Requêtes SQL : au minimum SELECT, CREATE, INSERT

## Lancement local (sans Docker)

```bash
cd back
export TEMPLATES_PATH=../front/templates
export STATIC_PATH=../front/static
export DB_PATH=./forum.db
go run ./cmd/server
```

## Lancement avec Docker (depuis la racine)

```bash
docker compose up --build
```
