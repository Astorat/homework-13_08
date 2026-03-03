package service

import (
	"blog-api/internal/model"
	"blog-api/internal/repository"
	"blog-api/pkg/auth"
	"context"
	"errors"
	"testing"
	"time"
)

// --- Mock repositories ---

type mockUserRepo struct {
	users       map[int]*model.User
	emailIndex  map[string]*model.User
	usernameIdx map[string]*model.User
	nextID      int
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{
		users:       make(map[int]*model.User),
		emailIndex:  make(map[string]*model.User),
		usernameIdx: make(map[string]*model.User),
		nextID:      1,
	}
}

func (m *mockUserRepo) Create(_ context.Context, user *model.User) error {
	if _, ok := m.emailIndex[user.Email]; ok {
		return repository.ErrUserExists
	}
	if _, ok := m.usernameIdx[user.Username]; ok {
		return repository.ErrUserExists
	}
	user.ID = m.nextID
	m.nextID++
	now := time.Now()
	user.CreatedAt = now
	user.UpdatedAt = now
	stored := *user
	m.users[user.ID] = &stored
	m.emailIndex[user.Email] = &stored
	m.usernameIdx[user.Username] = &stored
	return nil
}

func (m *mockUserRepo) GetByID(_ context.Context, id int) (*model.User, error) {
	u, ok := m.users[id]
	if !ok {
		return nil, repository.ErrUserNotFound
	}
	copy := *u
	return &copy, nil
}

func (m *mockUserRepo) GetByEmail(_ context.Context, email string) (*model.User, error) {
	u, ok := m.emailIndex[email]
	if !ok {
		return nil, repository.ErrUserNotFound
	}
	copy := *u
	return &copy, nil
}

func (m *mockUserRepo) GetByUsername(_ context.Context, username string) (*model.User, error) {
	u, ok := m.usernameIdx[username]
	if !ok {
		return nil, repository.ErrUserNotFound
	}
	copy := *u
	return &copy, nil
}

func (m *mockUserRepo) ExistsByEmail(_ context.Context, email string) (bool, error) {
	_, ok := m.emailIndex[email]
	return ok, nil
}

func (m *mockUserRepo) ExistsByUsername(_ context.Context, username string) (bool, error) {
	_, ok := m.usernameIdx[username]
	return ok, nil
}

type mockPostRepo struct {
	posts  map[int]*model.Post
	nextID int
}

func newMockPostRepo() *mockPostRepo {
	return &mockPostRepo{
		posts:  make(map[int]*model.Post),
		nextID: 1,
	}
}

func (m *mockPostRepo) Create(_ context.Context, post *model.Post) error {
	post.ID = m.nextID
	m.nextID++
	now := time.Now()
	post.CreatedAt = now
	post.UpdatedAt = now
	stored := *post
	m.posts[post.ID] = &stored
	return nil
}

func (m *mockPostRepo) GetByID(_ context.Context, id int) (*model.Post, error) {
	p, ok := m.posts[id]
	if !ok {
		return nil, repository.ErrPostNotFound
	}
	copy := *p
	return &copy, nil
}

func (m *mockPostRepo) GetAll(_ context.Context, limit, offset int) ([]*model.Post, error) {
	var result []*model.Post
	i := 0
	for _, p := range m.posts {
		if i >= offset && len(result) < limit {
			copy := *p
			result = append(result, &copy)
		}
		i++
	}
	return result, nil
}

func (m *mockPostRepo) GetTotalCount(_ context.Context) (int, error) {
	return len(m.posts), nil
}

func (m *mockPostRepo) GetCountByAuthorID(_ context.Context, authorID int) (int, error) {
	count := 0
	for _, p := range m.posts {
		if p.AuthorID == authorID {
			count++
		}
	}
	return count, nil
}

func (m *mockPostRepo) Update(_ context.Context, post *model.Post) error {
	if _, ok := m.posts[post.ID]; !ok {
		return repository.ErrPostNotFound
	}
	post.UpdatedAt = time.Now()
	stored := *post
	m.posts[post.ID] = &stored
	return nil
}

func (m *mockPostRepo) Delete(_ context.Context, id int) error {
	if _, ok := m.posts[id]; !ok {
		return repository.ErrPostNotFound
	}
	delete(m.posts, id)
	return nil
}

func (m *mockPostRepo) Exists(_ context.Context, id int) (bool, error) {
	_, ok := m.posts[id]
	return ok, nil
}

func (m *mockPostRepo) GetByAuthorID(_ context.Context, authorID int, limit, offset int) ([]*model.Post, error) {
	var result []*model.Post
	i := 0
	for _, p := range m.posts {
		if p.AuthorID == authorID {
			if i >= offset && len(result) < limit {
				copy := *p
				result = append(result, &copy)
			}
			i++
		}
	}
	return result, nil
}

type mockCommentRepo struct {
	comments map[int]*model.Comment
	nextID   int
}

func newMockCommentRepo() *mockCommentRepo {
	return &mockCommentRepo{
		comments: make(map[int]*model.Comment),
		nextID:   1,
	}
}

func (m *mockCommentRepo) Create(_ context.Context, comment *model.Comment) error {
	comment.ID = m.nextID
	m.nextID++
	now := time.Now()
	comment.CreatedAt = now
	comment.UpdatedAt = now
	stored := *comment
	m.comments[comment.ID] = &stored
	return nil
}

func (m *mockCommentRepo) GetByID(_ context.Context, id int) (*model.Comment, error) {
	c, ok := m.comments[id]
	if !ok {
		return nil, repository.ErrCommentNotFound
	}
	copy := *c
	return &copy, nil
}

func (m *mockCommentRepo) GetByPostID(_ context.Context, postID int, limit, offset int) ([]*model.Comment, error) {
	var result []*model.Comment
	i := 0
	for _, c := range m.comments {
		if c.PostID == postID {
			if i >= offset && len(result) < limit {
				copy := *c
				result = append(result, &copy)
			}
			i++
		}
	}
	return result, nil
}

func (m *mockCommentRepo) GetCountByPostID(_ context.Context, postID int) (int, error) {
	count := 0
	for _, c := range m.comments {
		if c.PostID == postID {
			count++
		}
	}
	return count, nil
}

// --- Tests ---

func newTestJWT() *auth.JWTManager {
	return auth.NewJWTManager("test-secret-key", 1)
}

func TestUserService_Register_Success(t *testing.T) {
	userRepo := newMockUserRepo()
	svc := NewUserService(userRepo, newTestJWT())

	resp, err := svc.Register(context.Background(), &model.UserCreateRequest{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Token == "" {
		t.Error("expected non-empty token")
	}
	if resp.User.Username != "testuser" {
		t.Errorf("expected username 'testuser', got '%s'", resp.User.Username)
	}
	if resp.User.Email != "test@example.com" {
		t.Errorf("expected email 'test@example.com', got '%s'", resp.User.Email)
	}
}

func TestUserService_Register_ValidationError(t *testing.T) {
	userRepo := newMockUserRepo()
	svc := NewUserService(userRepo, newTestJWT())

	tests := []struct {
		name string
		req  model.UserCreateRequest
	}{
		{"empty username", model.UserCreateRequest{Username: "", Email: "a@b.com", Password: "123456"}},
		{"short username", model.UserCreateRequest{Username: "ab", Email: "a@b.com", Password: "123456"}},
		{"empty email", model.UserCreateRequest{Username: "user", Email: "", Password: "123456"}},
		{"invalid email", model.UserCreateRequest{Username: "user", Email: "notanemail", Password: "123456"}},
		{"empty password", model.UserCreateRequest{Username: "user", Email: "a@b.com", Password: ""}},
		{"short password", model.UserCreateRequest{Username: "user", Email: "a@b.com", Password: "12345"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.Register(context.Background(), &tt.req)
			if err == nil {
				t.Fatal("expected validation error, got nil")
			}
			var valErr *ValidationError
			if !errors.As(err, &valErr) {
				t.Errorf("expected ValidationError, got %T: %v", err, err)
			}
		})
	}
}

func TestUserService_Register_DuplicateEmail(t *testing.T) {
	userRepo := newMockUserRepo()
	svc := NewUserService(userRepo, newTestJWT())

	req := &model.UserCreateRequest{Username: "user1", Email: "dup@example.com", Password: "password123"}
	_, err := svc.Register(context.Background(), req)
	if err != nil {
		t.Fatalf("first register failed: %v", err)
	}

	_, err = svc.Register(context.Background(), &model.UserCreateRequest{
		Username: "user2",
		Email:    "dup@example.com",
		Password: "password123",
	})
	if !errors.Is(err, ErrUserAlreadyExists) {
		t.Errorf("expected ErrUserAlreadyExists, got %v", err)
	}
}

func TestUserService_Login_Success(t *testing.T) {
	userRepo := newMockUserRepo()
	svc := NewUserService(userRepo, newTestJWT())

	_, err := svc.Register(context.Background(), &model.UserCreateRequest{
		Username: "loginuser",
		Email:    "login@example.com",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("register failed: %v", err)
	}

	resp, err := svc.Login(context.Background(), &model.UserLoginRequest{
		Email:    "login@example.com",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("login failed: %v", err)
	}
	if resp.Token == "" {
		t.Error("expected non-empty token")
	}
}

func TestUserService_Login_WrongPassword(t *testing.T) {
	userRepo := newMockUserRepo()
	svc := NewUserService(userRepo, newTestJWT())

	_, _ = svc.Register(context.Background(), &model.UserCreateRequest{
		Username: "user",
		Email:    "user@example.com",
		Password: "correctpass",
	})

	_, err := svc.Login(context.Background(), &model.UserLoginRequest{
		Email:    "user@example.com",
		Password: "wrongpass",
	})
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestUserService_Login_UserNotFound(t *testing.T) {
	userRepo := newMockUserRepo()
	svc := NewUserService(userRepo, newTestJWT())

	_, err := svc.Login(context.Background(), &model.UserLoginRequest{
		Email:    "noone@example.com",
		Password: "password",
	})
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestPostService_Create_Success(t *testing.T) {
	userRepo := newMockUserRepo()
	postRepo := newMockPostRepo()
	userRepo.Create(context.Background(), &model.User{Username: "author", Email: "a@b.com", Password: "x"})
	svc := NewPostService(postRepo, userRepo)

	resp, err := svc.Create(context.Background(), 1, &model.PostCreateRequest{
		Title:   "Test Post",
		Content: "Some content here",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Title != "Test Post" {
		t.Errorf("expected title 'Test Post', got '%s'", resp.Title)
	}
	if resp.Author.Username != "author" {
		t.Errorf("expected author 'author', got '%s'", resp.Author.Username)
	}
}

func TestPostService_Create_ValidationError(t *testing.T) {
	svc := NewPostService(newMockPostRepo(), newMockUserRepo())

	_, err := svc.Create(context.Background(), 1, &model.PostCreateRequest{Title: "", Content: "x"})
	if err == nil {
		t.Fatal("expected validation error")
	}
	var valErr *ValidationError
	if !errors.As(err, &valErr) {
		t.Errorf("expected ValidationError, got %T", err)
	}
}

func TestPostService_Update_Forbidden(t *testing.T) {
	userRepo := newMockUserRepo()
	postRepo := newMockPostRepo()
	userRepo.Create(context.Background(), &model.User{Username: "a", Email: "a@b.com", Password: "x"})
	svc := NewPostService(postRepo, userRepo)

	svc.Create(context.Background(), 1, &model.PostCreateRequest{Title: "T", Content: "C"})

	_, err := svc.Update(context.Background(), 1, 999, &model.PostUpdateRequest{Title: "New", Content: "New"})
	if !errors.Is(err, ErrForbidden) {
		t.Errorf("expected ErrForbidden, got %v", err)
	}
}

func TestPostService_Update_NotFound(t *testing.T) {
	svc := NewPostService(newMockPostRepo(), newMockUserRepo())

	_, err := svc.Update(context.Background(), 999, 1, &model.PostUpdateRequest{Title: "T", Content: "C"})
	if !errors.Is(err, ErrPostNotFound) {
		t.Errorf("expected ErrPostNotFound, got %v", err)
	}
}

func TestPostService_Delete_Forbidden(t *testing.T) {
	userRepo := newMockUserRepo()
	postRepo := newMockPostRepo()
	userRepo.Create(context.Background(), &model.User{Username: "a", Email: "a@b.com", Password: "x"})
	svc := NewPostService(postRepo, userRepo)

	svc.Create(context.Background(), 1, &model.PostCreateRequest{Title: "T", Content: "C"})

	err := svc.Delete(context.Background(), 1, 999)
	if !errors.Is(err, ErrForbidden) {
		t.Errorf("expected ErrForbidden, got %v", err)
	}
}

func TestPostService_Delete_Success(t *testing.T) {
	userRepo := newMockUserRepo()
	postRepo := newMockPostRepo()
	userRepo.Create(context.Background(), &model.User{Username: "a", Email: "a@b.com", Password: "x"})
	svc := NewPostService(postRepo, userRepo)

	svc.Create(context.Background(), 1, &model.PostCreateRequest{Title: "T", Content: "C"})

	err := svc.Delete(context.Background(), 1, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	_, err = svc.GetByID(context.Background(), 1)
	if !errors.Is(err, ErrPostNotFound) {
		t.Errorf("expected post to be deleted, got %v", err)
	}
}

func TestCommentService_Create_Success(t *testing.T) {
	userRepo := newMockUserRepo()
	postRepo := newMockPostRepo()
	commentRepo := newMockCommentRepo()
	userRepo.Create(context.Background(), &model.User{Username: "a", Email: "a@b.com", Password: "x"})
	postRepo.Create(context.Background(), &model.Post{Title: "T", Content: "C", AuthorID: 1})
	svc := NewCommentService(commentRepo, postRepo, userRepo)

	resp, err := svc.Create(context.Background(), 1, &model.CommentCreateRequest{Content: "Nice!", PostID: 1})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Content != "Nice!" {
		t.Errorf("expected content 'Nice!', got '%s'", resp.Content)
	}
	if resp.Author.Username != "a" {
		t.Errorf("expected author 'a', got '%s'", resp.Author.Username)
	}
}

func TestCommentService_Create_PostNotExists(t *testing.T) {
	svc := NewCommentService(newMockCommentRepo(), newMockPostRepo(), newMockUserRepo())

	_, err := svc.Create(context.Background(), 1, &model.CommentCreateRequest{Content: "Nice!", PostID: 999})
	if !errors.Is(err, ErrPostNotExists) {
		t.Errorf("expected ErrPostNotExists, got %v", err)
	}
}

func TestCommentService_Create_ValidationError(t *testing.T) {
	postRepo := newMockPostRepo()
	postRepo.Create(context.Background(), &model.Post{Title: "T", Content: "C", AuthorID: 1})
	svc := NewCommentService(newMockCommentRepo(), postRepo, newMockUserRepo())

	_, err := svc.Create(context.Background(), 1, &model.CommentCreateRequest{Content: "", PostID: 1})
	if err == nil {
		t.Fatal("expected validation error")
	}
	var valErr *ValidationError
	if !errors.As(err, &valErr) {
		t.Errorf("expected ValidationError, got %T", err)
	}
}

func TestPostService_GetAll_Pagination(t *testing.T) {
	userRepo := newMockUserRepo()
	postRepo := newMockPostRepo()
	userRepo.Create(context.Background(), &model.User{Username: "a", Email: "a@b.com", Password: "x"})
	svc := NewPostService(postRepo, userRepo)

	for i := 0; i < 5; i++ {
		svc.Create(context.Background(), 1, &model.PostCreateRequest{
			Title:   "Post",
			Content: "Content",
		})
	}

	posts, total, err := svc.GetAll(context.Background(), 2, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total != 5 {
		t.Errorf("expected total 5, got %d", total)
	}
	if len(posts) != 2 {
		t.Errorf("expected 2 posts, got %d", len(posts))
	}
}
