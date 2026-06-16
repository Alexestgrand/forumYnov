package models

// Structures partagées avec les templates HTML.

type User struct {
	ID       string
	Username string
	Email    string
}

type Category struct {
	ID       string
	Name     string
	Slug     string
	Selected bool
}

type PostPreview struct {
	ID           string
	Title        string
	Excerpt      string
	AuthorName   string
	CreatedAt    string
	ImageURL     string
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
	UpdatedAt    string
	ImageURL     string
	LikeCount    int
	DislikeCount int
	IsAuthor     bool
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

// PageData regroupe les champs utilisés par tous les templates.
type PageData struct {
	Title      string
	User       *User
	Error      string
	Success    string
	Categories []Category
	Posts      []PostPreview
	Filters    FilterState
	Form       AuthForm
	Post       Post
	Comment    Comment
	Comments   []Comment
}
