# Backend Go — Forum Ynov

Serveur HTTP du forum : authentification, SQLite, posts, commentaires, likes/dislikes.

## Structure

```
back/
├── cmd/server/main.go          # Point d'entree et routes
├── internal/
│   ├── auth/                   # Sessions, cookies, bcrypt
│   ├── db/                     # SQLite, schema, requetes
│   ├── handlers/               # Handlers HTTP
│   └── models/                 # Structures pour les templates
└── go.mod
```

## Fonctionnalites implementees

- Inscription / connexion / deconnexion
- Sessions par cookie (expiration 24h, une session active par utilisateur)
- Mots de passe hashes avec bcrypt
- CRUD posts (avec categories multiples et image)
- CRUD commentaires
- Like / dislike (posts et commentaires, toggle)
- Filtrage : categorie, mes posts, posts aimes
- Pages d'erreur 404 / 500
- Upload d'images JPEG, PNG, GIF (max 20 Mo)

## Base de donnees

Tables SQLite : `users`, `sessions`, `categories`, `posts`, `post_categories`, `comments`, `post_reactions`, `comment_reactions`.

Categories par defaut : General, Technologie, Aide.

## Lancement local

```bash
cd back
go run ./cmd/server
```

Variables utiles :

```bash
set TEMPLATES_PATH=../front/templates
set STATIC_PATH=../front/static
set DB_PATH=./forum.db
```

## Lancement Docker

Depuis la racine :

```bash
docker compose up --build
```

## Contrat front

Voir [../front/CONTRACT.md](../front/CONTRACT.md).
