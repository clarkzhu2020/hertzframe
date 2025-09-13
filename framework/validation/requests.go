package validation

// UserCreateRequest represents user creation request validation
type UserCreateRequest struct {
	Username string `json:"username" validate:"required|min:3|max:50|alpha_num"`
	Email    string `json:"email" validate:"required|email"`
	Password string `json:"password" validate:"required|min:8"`
	Age      int    `json:"age" validate:"numeric|min:18|max:120"`
}

// UserUpdateRequest represents user update request validation
type UserUpdateRequest struct {
	Username string `json:"username" validate:"min:3|max:50|alpha_num"`
	Email    string `json:"email" validate:"email"`
	Age      int    `json:"age" validate:"numeric|min:18|max:120"`
}

// PostCreateRequest represents post creation request validation
type PostCreateRequest struct {
	Title   string `json:"title" validate:"required|min:3|max:200"`
	Content string `json:"content" validate:"required|min:10"`
	Status  string `json:"status" validate:"in:draft,published,archived"`
	UserID  uint   `json:"user_id" validate:"required|numeric"`
}

// PostUpdateRequest represents post update request validation
type PostUpdateRequest struct {
	Title   string `json:"title" validate:"min:3|max:200"`
	Content string `json:"content" validate:"min:10"`
	Status  string `json:"status" validate:"in:draft,published,archived"`
}

// LoginRequest represents login request validation
type LoginRequest struct {
	Email    string `json:"email" validate:"required|email"`
	Password string `json:"password" validate:"required"`
}

// RegisterRequest represents registration request validation
type RegisterRequest struct {
	Username string `json:"username" validate:"required|min:3|max:50|alpha_num"`
	Email    string `json:"email" validate:"required|email"`
	Password string `json:"password" validate:"required|min:8"`
	Name     string `json:"name" validate:"required|min:2|max:100"`
}
