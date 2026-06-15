# Journal des prompts IA

Documentation des prompts utilisés pour ce projet (critère soutenance IA).

---

## Prompt 1 — Plan initial front + Docker

**Contexte :** Dépôt GitHub vide, sujet forum Ynov en PDF, répartition : moi = front + Docker, coéquipier = backend Go.

**Prompt :**
> Mettre en place le nécessaire pour un forum Ynov sans bonus : structure main/dev, dossiers front et back, templates HTML/CSS purs, Docker avec docker compose up, code clair et documenté.

**Résultat obtenu :** Plan détaillé avec arborescence, liste des templates, docker-compose, CONTRACT.md, workflow Git.

**Adaptation :** Validation du périmètre (front + Docker uniquement) et exclusion explicite des bonus OAuth, modération, HTTPS.

---

## Prompt 2 — Structure des templates Go

**Contexte :** Besoin d'un layout réutilisable sans framework frontend.

**Prompt :**
> Comment structurer les templates html/template avec un header/footer commun pour un forum en Go pur ?

**Résultat obtenu :** Pattern avec partials `header.html` et `footer.html`, chaque page appelle `{{template "header" .}}` puis `{{template "footer" .}}`.

**Adaptation :** Choix retenu car plus simple à expliquer à l'oral qu'un système de blocks imbriqués, et compatible avec `template.ParseFiles` sur tous les fichiers.

---

## Prompt 3 — Contrat front/backend

**Contexte :** Le coéquipier backend doit savoir quelles données passer aux templates.

**Prompt :**
> Rédiger un CONTRACT.md listant les routes HTTP, query params de filtrage, structs Go et champs formulaire pour chaque template du forum.

**Résultat obtenu :** Tableau des routes, structures `User`, `Post`, `Comment`, `FilterState`, détails multipart pour l'upload d'image.

**Correction :** Ajout manuel de `IsAuthor` et `Selected` sur les catégories, absents de la première version IA.

---

## Prompt 4 — Dockerfile multi-stage

**Contexte :** Le projet doit se lancer en une commande sans installation manuelle.

**Prompt :**
> Dockerfile Go multi-stage qui copie front/templates et front/static, expose le port 8080, persiste SQLite via volume.

**Résultat obtenu :** Build stage `golang:1.22-alpine`, runtime `alpine`, variables d'environnement pour les chemins.

**Limite rencontrée :** L'IA avait suggéré `ParseGlob("**/*.html")` qui n'est pas supporté nativement en Go — remplacé par `filepath.Walk`.

---

## Prompt 5 — Serveur stub pour valider Docker

**Contexte :** Le backend n'est pas encore prêt mais Docker doit démarrer pour la démo front.

**Prompt :**
> Créer un main.go stub minimal qui sert /static, affiche home.html avec des catégories de démo, et renvoie 503 sur les routes métier.

**Résultat obtenu :** Serveur avec `parseTemplates`, handlers GET pour `/`, `/login`, `/register`, route `/health`.

**Adaptation :** Message `StubNotice` dans le template home pour indiquer clairement le mode démonstration.

---

## Regard critique sur l'IA

L'IA propose parfois des patterns trop complexes (nested defines, globs invalides) ou oublie des champs métier (`IsAuthor`). Chaque proposition a été relue et simplifiée pour rester conforme au sujet et explicable en soutenance.
