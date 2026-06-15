# Contrat Front ↔ Backend

Ce document décrit l'interface entre le dossier `front/` (templates HTML/CSS) et le backend Go.
Le coéquipier backend doit implémenter les routes et passer les structures de données attendues aux templates.

## Variables d'environnement

| Variable | Description | Exemple |
|----------|-------------|---------|
| `PORT` | Port HTTP du serveur | `8080` |
| `DB_PATH` | Chemin du fichier SQLite | `/app/data/forum.db` |
| `TEMPLATES_PATH` | Dossier des templates | `/app/front/templates` |
| `STATIC_PATH` | Dossier des fichiers statiques | `/app/front/static` |

## Routes HTTP

| Méthode | Route | Template | Accès |
|---------|-------|----------|-------|
| GET | `/` | `home.html` | Tous |
| GET | `/login` | `login.html` | Guest |
| POST | `/login` | redirection | Guest |
| GET | `/register` | `register.html` | Guest |
| POST | `/register` | redirection | Guest |
| POST | `/logout` | redirection | User |
| GET | `/posts/new` | `post_form.html` | User |
| POST | `/posts` | redirection | User |
| GET | `/posts/{id}` | `post_view.html` | Tous |
| GET | `/posts/{id}/edit` | `post_form.html` | Auteur |
| POST | `/posts/{id}/edit` | redirection | Auteur |
| POST | `/posts/{id}/delete` | redirection | Auteur |
| POST | `/posts/{id}/comments` | redirection | User |
| GET | `/comments/{id}/edit` | `comment_form.html` | Auteur |
| POST | `/comments/{id}/edit` | redirection | Auteur |
| POST | `/comments/{id}/delete` | redirection | Auteur |
| POST | `/posts/{id}/like` | redirection | User |
| POST | `/posts/{id}/dislike` | redirection | User |
| POST | `/comments/{id}/like` | redirection | User |
| POST | `/comments/{id}/dislike` | redirection | User |
| GET | `/static/*` | fichiers statiques | Tous |
| GET | `/uploads/*` | images des posts | Tous |
| * | routes inconnues | `errors/404.html` | Tous |
| * | erreur serveur | `errors/500.html` | Tous |

## Filtres de la page d'accueil (query params)

| Paramètre | Type | Description |
|-----------|------|-------------|
| `category` | string (slug) | Filtre par catégorie |
| `mine` | `1` si coché | Posts de l'utilisateur connecté |
| `liked` | `1` si coché | Posts likés par l'utilisateur connecté |

Exemple : `/?category=technologie&mine=1`

## Structures Go attendues

```go
type User struct {
    ID       string
    Username string
    Email    string
}

type Category struct {
    ID       string
    Name     string
    Slug     string
    Selected bool // true si sélectionnée dans un formulaire
}

type PostPreview struct {
    ID           string
    Title        string
    Excerpt      string
    AuthorName   string
    CreatedAt    string // format affichable, ex: "15/06/2026 14:30"
    ImageURL     string // ex: "/uploads/abc.jpg" ou vide
    LikeCount    int
    DislikeCount int
    CommentCount int
    Categories   []Category
}

type Post struct {
    ID           string
    Title        string
    Content      string
    AuthorName   string
    CreatedAt    string
    UpdatedAt    string // vide si jamais modifié
    ImageURL     string
    LikeCount    int
    DislikeCount int
    IsAuthor     bool // true si l'utilisateur connecté est l'auteur
    Categories   []Category
}

type Comment struct {
    ID           string
    Content      string
    AuthorName   string
    CreatedAt    string
    UpdatedAt    string
    LikeCount    int
    DislikeCount int
    IsAuthor     bool
}

type FilterState struct {
    Category string
    Mine     bool
    Liked    bool
}

type AuthForm struct {
    Email    string
    Username string
}
```

## Données par template

### Partiel `header` / `footer`

Champs communs via `PageData` :

```go
type PageData struct {
    Title    string
    User     *User // nil si guest
    Error    string
    Success  string
}
```

### `home.html`

```go
type HomeData struct {
    PageData
    Categories []Category
    Posts      []PostPreview
    Filters    FilterState
}
```

### `login.html` / `register.html`

```go
type AuthPageData struct {
    PageData
    Form AuthForm // pour pré-remplir après erreur de validation
}
```

Champs formulaire :
- Login : `email`, `password`
- Register : `email`, `username`, `password`

### `post_form.html`

```go
type PostFormData struct {
    PageData
    Post       Post // ID vide = création
    Categories []Category // avec Selected pour les checkboxes
}
```

Formulaire `multipart/form-data` :
- `title` (text, requis)
- `content` (textarea, requis)
- `categories` (checkboxes, valeurs = ID catégorie, plusieurs possibles)
- `image` (file, optionnel en édition)

### `post_view.html`

```go
type PostViewData struct {
    PageData
    Post     Post
    Comments []Comment
}
```

### `comment_form.html`

```go
type CommentFormData struct {
    PageData
    Post    Post // titre + ID pour le lien retour
    Comment Comment
}
```

### `errors/404.html` et `errors/500.html`

Utilisent `PageData` avec `Title` renseigné.

## Upload d'images

- Dossier de stockage : `front/static/uploads/` (monté en volume Docker)
- URL publique : `/uploads/{filename}`
- Formats acceptés : JPEG, PNG, GIF
- Le backend valide le format et enregistre le fichier avec un nom unique (UUID recommandé)

## Sessions et cookies

- Cookie de session avec date d'expiration
- Une seule session active par utilisateur
- Le template affiche la navigation connectée si `User != nil`

## Notes pour le backend

1. Parser tous les fichiers `.html` du dossier `templates/` (y compris `partials/` et `errors/`).
2. Les pages appellent `{{template "header" .}}` puis `{{template "footer" .}}`.
3. Protéger les routes POST réservées aux utilisateurs connectés (redirection vers `/login` si guest).
4. Vérifier que seul l'auteur peut éditer/supprimer ses posts et commentaires (`IsAuthor`).
