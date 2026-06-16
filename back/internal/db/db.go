package db

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Alexestgrand/forumYnov/back/internal/models"
	"github.com/google/uuid"
	_ "modernc.org/sqlite"
)

var (
	ErrEmailTaken         = errors.New("email deja utilise")
	ErrInvalidCredentials = errors.New("identifiants invalides")
	ErrNotFound           = errors.New("introuvable")
	ErrForbidden          = errors.New("acces refuse")
)

type DB struct {
	conn *sql.DB
}

type PostFilters struct {
	CategorySlug  string
	AuthorID      string
	LikedByUserID string
}

func Open(path string) (*DB, error) {
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if err := conn.Ping(); err != nil {
		return nil, err
	}

	d := &DB{conn: conn}
	if err := d.migrate(); err != nil {
		return nil, err
	}
	return d, nil
}

func (d *DB) Close() error {
	return d.conn.Close()
}

func (d *DB) migrate() error {
	schema := `
CREATE TABLE IF NOT EXISTS users (
	id TEXT PRIMARY KEY,
	email TEXT NOT NULL UNIQUE,
	username TEXT NOT NULL,
	password_hash TEXT NOT NULL,
	created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS sessions (
	id TEXT PRIMARY KEY,
	user_id TEXT NOT NULL,
	expires_at TEXT NOT NULL,
	FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS categories (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	slug TEXT NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS posts (
	id TEXT PRIMARY KEY,
	user_id TEXT NOT NULL,
	title TEXT NOT NULL,
	content TEXT NOT NULL,
	image_path TEXT,
	created_at TEXT NOT NULL,
	updated_at TEXT,
	FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS post_categories (
	post_id TEXT NOT NULL,
	category_id TEXT NOT NULL,
	PRIMARY KEY (post_id, category_id),
	FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
	FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS comments (
	id TEXT PRIMARY KEY,
	post_id TEXT NOT NULL,
	user_id TEXT NOT NULL,
	content TEXT NOT NULL,
	created_at TEXT NOT NULL,
	updated_at TEXT,
	FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
	FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS post_reactions (
	post_id TEXT NOT NULL,
	user_id TEXT NOT NULL,
	value INTEGER NOT NULL,
	PRIMARY KEY (post_id, user_id),
	FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
	FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS comment_reactions (
	comment_id TEXT NOT NULL,
	user_id TEXT NOT NULL,
	value INTEGER NOT NULL,
	PRIMARY KEY (comment_id, user_id),
	FOREIGN KEY (comment_id) REFERENCES comments(id) ON DELETE CASCADE,
	FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
`
	if _, err := d.conn.Exec(schema); err != nil {
		return err
	}
	return d.seedCategories()
}

func (d *DB) seedCategories() error {
	categories := []models.Category{
		{Name: "General", Slug: "general"},
		{Name: "Technologie", Slug: "technologie"},
		{Name: "Aide", Slug: "aide"},
	}
	for _, c := range categories {
		var count int
		if err := d.conn.QueryRow(`SELECT COUNT(*) FROM categories WHERE slug = ?`, c.Slug).Scan(&count); err != nil {
			return err
		}
		if count > 0 {
			continue
		}
		if _, err := d.conn.Exec(
			`INSERT INTO categories (id, name, slug) VALUES (?, ?, ?)`,
			uuid.NewString(), c.Name, c.Slug,
		); err != nil {
			return err
		}
	}
	return nil
}

func (d *DB) CreateUser(email, username, passwordHash string) (*models.User, error) {
	id := uuid.NewString()
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := d.conn.Exec(
		`INSERT INTO users (id, email, username, password_hash, created_at) VALUES (?, ?, ?, ?, ?)`,
		id, strings.ToLower(strings.TrimSpace(email)), strings.TrimSpace(username), passwordHash, now,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return nil, ErrEmailTaken
		}
		return nil, err
	}
	return &models.User{ID: id, Email: email, Username: username}, nil
}

func (d *DB) GetUserByEmail(email string) (*models.User, string, error) {
	var user models.User
	var hash string
	err := d.conn.QueryRow(
		`SELECT id, email, username, password_hash FROM users WHERE email = ?`,
		strings.ToLower(strings.TrimSpace(email)),
	).Scan(&user.ID, &user.Email, &user.Username, &hash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, "", ErrInvalidCredentials
		}
		return nil, "", err
	}
	return &user, hash, nil
}

func (d *DB) GetUserByID(id string) (*models.User, error) {
	var user models.User
	err := d.conn.QueryRow(
		`SELECT id, email, username FROM users WHERE id = ?`, id,
	).Scan(&user.ID, &user.Email, &user.Username)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &user, nil
}

func (d *DB) CreateSession(id, userID string, expiresAt time.Time) error {
	_, err := d.conn.Exec(
		`INSERT INTO sessions (id, user_id, expires_at) VALUES (?, ?, ?)`,
		id, userID, expiresAt.UTC().Format(time.RFC3339),
	)
	return err
}

func (d *DB) DeleteUserSessions(userID string) error {
	_, err := d.conn.Exec(`DELETE FROM sessions WHERE user_id = ?`, userID)
	return err
}

func (d *DB) GetSession(id string) (string, time.Time, error) {
	var userID, expiresRaw string
	err := d.conn.QueryRow(
		`SELECT user_id, expires_at FROM sessions WHERE id = ?`, id,
	).Scan(&userID, &expiresRaw)
	if err != nil {
		return "", time.Time{}, err
	}
	expiresAt, err := time.Parse(time.RFC3339, expiresRaw)
	if err != nil {
		return "", time.Time{}, err
	}
	return userID, expiresAt, nil
}

func (d *DB) DeleteSession(id string) error {
	_, err := d.conn.Exec(`DELETE FROM sessions WHERE id = ?`, id)
	return err
}

func (d *DB) ListCategories() ([]models.Category, error) {
	rows, err := d.conn.Query(`SELECT id, name, slug FROM categories ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Slug); err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, rows.Err()
}

func (d *DB) ListCategoriesWithSelection(selectedIDs map[string]bool) ([]models.Category, error) {
	categories, err := d.ListCategories()
	if err != nil {
		return nil, err
	}
	for i := range categories {
		categories[i].Selected = selectedIDs[categories[i].ID]
	}
	return categories, nil
}

func (d *DB) ListPosts(filters PostFilters) ([]models.PostPreview, error) {
	query := `
SELECT p.id, p.title, p.content, p.image_path, p.created_at,
       u.username,
       COALESCE(SUM(CASE WHEN pr.value = 1 THEN 1 ELSE 0 END), 0) AS likes,
       COALESCE(SUM(CASE WHEN pr.value = -1 THEN 1 ELSE 0 END), 0) AS dislikes,
       (SELECT COUNT(*) FROM comments c WHERE c.post_id = p.id) AS comment_count
FROM posts p
JOIN users u ON u.id = p.user_id
LEFT JOIN post_reactions pr ON pr.post_id = p.id
`
	var args []any
	var where []string

	if filters.CategorySlug != "" {
		query += ` JOIN post_categories pc ON pc.post_id = p.id
		           JOIN categories cat ON cat.id = pc.category_id `
		where = append(where, `cat.slug = ?`)
		args = append(args, filters.CategorySlug)
	}
	if filters.AuthorID != "" {
		where = append(where, `p.user_id = ?`)
		args = append(args, filters.AuthorID)
	}
	if filters.LikedByUserID != "" {
		where = append(where, `EXISTS (
			SELECT 1 FROM post_reactions pr2
			WHERE pr2.post_id = p.id AND pr2.user_id = ? AND pr2.value = 1
		)`)
		args = append(args, filters.LikedByUserID)
	}

	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}

	query += `
GROUP BY p.id
ORDER BY p.created_at DESC
`

	rows, err := d.conn.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.PostPreview
	for rows.Next() {
		var p models.PostPreview
		var content, imagePath, createdRaw string
		if err := rows.Scan(
			&p.ID, &p.Title, &content, &imagePath, &createdRaw,
			&p.AuthorName, &p.LikeCount, &p.DislikeCount, &p.CommentCount,
		); err != nil {
			return nil, err
		}
		p.Excerpt = excerpt(content)
		p.CreatedAt = formatDate(createdRaw)
		p.ImageURL = imageURL(imagePath)
		p.Categories, err = d.getPostCategories(p.ID)
		if err != nil {
			return nil, err
		}
		posts = append(posts, p)
	}
	return posts, rows.Err()
}

func (d *DB) GetPost(id string, currentUserID string) (*models.Post, error) {
	var p models.Post
	var userID, imagePath, createdRaw string
	var updatedRaw sql.NullString
	err := d.conn.QueryRow(`
SELECT p.id, p.title, p.content, p.image_path, p.created_at, p.updated_at,
       u.username, p.user_id
FROM posts p
JOIN users u ON u.id = p.user_id
WHERE p.id = ?`, id).Scan(
		&p.ID, &p.Title, &p.Content, &imagePath, &createdRaw, &updatedRaw,
		&p.AuthorName, &userID,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	p.CreatedAt = formatDate(createdRaw)
	if updatedRaw.Valid {
		p.UpdatedAt = formatDate(updatedRaw.String)
	}
	p.ImageURL = imageURL(imagePath)
	p.IsAuthor = currentUserID != "" && currentUserID == userID
	p.Categories, err = d.getPostCategories(p.ID)
	if err != nil {
		return nil, err
	}

	likeCount, dislikeCount, err := d.getPostReactionCounts(p.ID)
	if err != nil {
		return nil, err
	}
	p.LikeCount = likeCount
	p.DislikeCount = dislikeCount
	return &p, nil
}

func (d *DB) CreatePost(userID, title, content, imagePath string, categoryIDs []string) (string, error) {
	id := uuid.NewString()
	now := time.Now().UTC().Format(time.RFC3339)
	tx, err := d.conn.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(
		`INSERT INTO posts (id, user_id, title, content, image_path, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		id, userID, title, content, imagePath, now,
	); err != nil {
		return "", err
	}
	if err := insertPostCategories(tx, id, categoryIDs); err != nil {
		return "", err
	}
	return id, tx.Commit()
}

func (d *DB) UpdatePost(postID, userID, title, content, imagePath string, categoryIDs []string, keepImage bool) error {
	owner, err := d.getPostOwner(postID)
	if err != nil {
		return err
	}
	if owner != userID {
		return ErrForbidden
	}

	now := time.Now().UTC().Format(time.RFC3339)
	tx, err := d.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if keepImage {
		_, err = tx.Exec(
			`UPDATE posts SET title = ?, content = ?, updated_at = ? WHERE id = ?`,
			title, content, now, postID,
		)
	} else {
		_, err = tx.Exec(
			`UPDATE posts SET title = ?, content = ?, image_path = ?, updated_at = ? WHERE id = ?`,
			title, content, imagePath, now, postID,
		)
	}
	if err != nil {
		return err
	}

	if _, err := tx.Exec(`DELETE FROM post_categories WHERE post_id = ?`, postID); err != nil {
		return err
	}
	if err := insertPostCategories(tx, postID, categoryIDs); err != nil {
		return err
	}
	return tx.Commit()
}

func (d *DB) DeletePost(postID, userID string) error {
	owner, err := d.getPostOwner(postID)
	if err != nil {
		return err
	}
	if owner != userID {
		return ErrForbidden
	}
	_, err = d.conn.Exec(`DELETE FROM posts WHERE id = ?`, postID)
	return err
}

func (d *DB) GetPostImagePath(postID string) (string, error) {
	var path sql.NullString
	err := d.conn.QueryRow(`SELECT image_path FROM posts WHERE id = ?`, postID).Scan(&path)
	if err != nil {
		return "", err
	}
	if path.Valid {
		return path.String, nil
	}
	return "", nil
}

func (d *DB) ListComments(postID, currentUserID string) ([]models.Comment, error) {
	rows, err := d.conn.Query(`
SELECT c.id, c.content, c.created_at, c.updated_at, u.username, c.user_id,
       COALESCE(SUM(CASE WHEN cr.value = 1 THEN 1 ELSE 0 END), 0),
       COALESCE(SUM(CASE WHEN cr.value = -1 THEN 1 ELSE 0 END), 0)
FROM comments c
JOIN users u ON u.id = c.user_id
LEFT JOIN comment_reactions cr ON cr.comment_id = c.id
WHERE c.post_id = ?
GROUP BY c.id
ORDER BY c.created_at ASC`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []models.Comment
	for rows.Next() {
		var c models.Comment
		var userID, createdRaw string
		var updatedRaw sql.NullString
		if err := rows.Scan(
			&c.ID, &c.Content, &createdRaw, &updatedRaw, &c.AuthorName, &userID,
			&c.LikeCount, &c.DislikeCount,
		); err != nil {
			return nil, err
		}
		c.CreatedAt = formatDate(createdRaw)
		if updatedRaw.Valid {
			c.UpdatedAt = formatDate(updatedRaw.String)
		}
		c.IsAuthor = currentUserID != "" && currentUserID == userID
		comments = append(comments, c)
	}
	return comments, rows.Err()
}

func (d *DB) CreateComment(postID, userID, content string) error {
	_, err := d.conn.Exec(
		`INSERT INTO comments (id, post_id, user_id, content, created_at) VALUES (?, ?, ?, ?, ?)`,
		uuid.NewString(), postID, userID, content, time.Now().UTC().Format(time.RFC3339),
	)
	return err
}

func (d *DB) GetComment(id string) (*models.Comment, string, string, error) {
	var c models.Comment
	var userID, postID, createdRaw string
	var updatedRaw sql.NullString
	err := d.conn.QueryRow(`
SELECT c.id, c.content, c.created_at, c.updated_at, u.username, c.user_id, c.post_id
FROM comments c
JOIN users u ON u.id = c.user_id
WHERE c.id = ?`, id).Scan(
		&c.ID, &c.Content, &createdRaw, &updatedRaw, &c.AuthorName, &userID, &postID,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, "", "", ErrNotFound
		}
		return nil, "", "", err
	}
	c.CreatedAt = formatDate(createdRaw)
	if updatedRaw.Valid {
		c.UpdatedAt = formatDate(updatedRaw.String)
	}
	return &c, userID, postID, nil
}

func (d *DB) UpdateComment(commentID, userID, content string) error {
	owner, err := d.getCommentOwner(commentID)
	if err != nil {
		return err
	}
	if owner != userID {
		return ErrForbidden
	}
	_, err = d.conn.Exec(
		`UPDATE comments SET content = ?, updated_at = ? WHERE id = ?`,
		content, time.Now().UTC().Format(time.RFC3339), commentID,
	)
	return err
}

func (d *DB) DeleteComment(commentID, userID string) error {
	owner, err := d.getCommentOwner(commentID)
	if err != nil {
		return err
	}
	if owner != userID {
		return ErrForbidden
	}
	_, err = d.conn.Exec(`DELETE FROM comments WHERE id = ?`, commentID)
	return err
}

func (d *DB) TogglePostReaction(postID, userID string, value int) error {
	var current sql.NullInt64
	err := d.conn.QueryRow(
		`SELECT value FROM post_reactions WHERE post_id = ? AND user_id = ?`,
		postID, userID,
	).Scan(&current)

	if errors.Is(err, sql.ErrNoRows) {
		_, err = d.conn.Exec(
			`INSERT INTO post_reactions (post_id, user_id, value) VALUES (?, ?, ?)`,
			postID, userID, value,
		)
		return err
	}
	if err != nil {
		return err
	}
	if int(current.Int64) == value {
		_, err = d.conn.Exec(
			`DELETE FROM post_reactions WHERE post_id = ? AND user_id = ?`,
			postID, userID,
		)
		return err
	}
	_, err = d.conn.Exec(
		`UPDATE post_reactions SET value = ? WHERE post_id = ? AND user_id = ?`,
		value, postID, userID,
	)
	return err
}

func (d *DB) ToggleCommentReaction(commentID, userID string, value int) error {
	var current sql.NullInt64
	err := d.conn.QueryRow(
		`SELECT value FROM comment_reactions WHERE comment_id = ? AND user_id = ?`,
		commentID, userID,
	).Scan(&current)

	if errors.Is(err, sql.ErrNoRows) {
		_, err = d.conn.Exec(
			`INSERT INTO comment_reactions (comment_id, user_id, value) VALUES (?, ?, ?)`,
			commentID, userID, value,
		)
		return err
	}
	if err != nil {
		return err
	}
	if int(current.Int64) == value {
		_, err = d.conn.Exec(
			`DELETE FROM comment_reactions WHERE comment_id = ? AND user_id = ?`,
			commentID, userID,
		)
		return err
	}
	_, err = d.conn.Exec(
		`UPDATE comment_reactions SET value = ? WHERE comment_id = ? AND user_id = ?`,
		value, commentID, userID,
	)
	return err
}

func insertPostCategories(tx *sql.Tx, postID string, categoryIDs []string) error {
	for _, categoryID := range categoryIDs {
		if categoryID == "" {
			continue
		}
		if _, err := tx.Exec(
			`INSERT INTO post_categories (post_id, category_id) VALUES (?, ?)`,
			postID, categoryID,
		); err != nil {
			return err
		}
	}
	return nil
}

func (d *DB) getPostCategories(postID string) ([]models.Category, error) {
	rows, err := d.conn.Query(`
SELECT c.id, c.name, c.slug
FROM categories c
JOIN post_categories pc ON pc.category_id = c.id
WHERE pc.post_id = ?
ORDER BY c.name`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Slug); err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, rows.Err()
}

func (d *DB) getPostReactionCounts(postID string) (int, int, error) {
	var likes, dislikes int
	err := d.conn.QueryRow(`
SELECT
	COALESCE(SUM(CASE WHEN value = 1 THEN 1 ELSE 0 END), 0),
	COALESCE(SUM(CASE WHEN value = -1 THEN 1 ELSE 0 END), 0)
FROM post_reactions WHERE post_id = ?`, postID).Scan(&likes, &dislikes)
	return likes, dislikes, err
}

func (d *DB) getPostOwner(postID string) (string, error) {
	var userID string
	err := d.conn.QueryRow(`SELECT user_id FROM posts WHERE id = ?`, postID).Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return userID, err
}

func (d *DB) getCommentOwner(commentID string) (string, error) {
	var userID string
	err := d.conn.QueryRow(`SELECT user_id FROM comments WHERE id = ?`, commentID).Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return userID, err
}

func excerpt(content string) string {
	content = strings.TrimSpace(content)
	if len(content) <= 150 {
		return content
	}
	return content[:150] + "..."
}

func formatDate(raw string) string {
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return raw
	}
	return t.Local().Format("02/01/2006 15:04")
}

func imageURL(path string) string {
	if path == "" {
		return ""
	}
	return "/uploads/" + path
}

func (d *DB) PostExists(postID string) bool {
	var count int
	err := d.conn.QueryRow(`SELECT COUNT(*) FROM posts WHERE id = ?`, postID).Scan(&count)
	return err == nil && count > 0
}

func (d *DB) EnsurePostAccess(postID string) error {
	if !d.PostExists(postID) {
		return fmt.Errorf("%w: post", ErrNotFound)
	}
	return nil
}
