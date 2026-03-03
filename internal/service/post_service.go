package service

import (
	"blog-api/internal/model"
	"blog-api/internal/repository"
	"context"
	"errors"
	"log"
)

type PostService struct {
	postRepo repository.PostRepository
	userRepo repository.UserRepository
}

func NewPostService(postRepo repository.PostRepository, userRepo repository.UserRepository) *PostService {
	return &PostService{
		postRepo: postRepo,
		userRepo: userRepo,
	}
}

func (s *PostService) Create(ctx context.Context, userID int, req *model.PostCreateRequest) (*model.PostResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, NewValidationError(err.Error())
	}

	post := &model.Post{
		Title:    req.Title,
		Content:  req.Content,
		AuthorID: userID,
	}

	if err := s.postRepo.Create(ctx, post); err != nil {
		return nil, err
	}

	return s.enrichPost(ctx, post), nil
}

func (s *PostService) GetByID(ctx context.Context, id int) (*model.PostResponse, error) {
	post, err := s.postRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrPostNotFound) {
			return nil, ErrPostNotFound
		}
		return nil, err
	}
	return s.enrichPost(ctx, post), nil
}

func (s *PostService) GetAll(ctx context.Context, limit, offset int) ([]*model.PostResponse, int, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	posts, err := s.postRepo.GetAll(ctx, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	total, err := s.postRepo.GetTotalCount(ctx)
	if err != nil {
		return nil, 0, err
	}

	return s.enrichPosts(ctx, posts), total, nil
}

func (s *PostService) Update(ctx context.Context, id int, userID int, req *model.PostUpdateRequest) (*model.PostResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, NewValidationError(err.Error())
	}

	post, err := s.postRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrPostNotFound) {
			return nil, ErrPostNotFound
		}
		return nil, err
	}

	if !post.CanBeEditedBy(userID) {
		return nil, ErrForbidden
	}

	post.Title = req.Title
	post.Content = req.Content

	if err := s.postRepo.Update(ctx, post); err != nil {
		return nil, err
	}

	return s.enrichPost(ctx, post), nil
}

func (s *PostService) Delete(ctx context.Context, id int, userID int) error {
	post, err := s.postRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrPostNotFound) {
			return ErrPostNotFound
		}
		return err
	}

	if !post.CanBeDeletedBy(userID) {
		return ErrForbidden
	}

	return s.postRepo.Delete(ctx, id)
}

func (s *PostService) enrichPost(ctx context.Context, post *model.Post) *model.PostResponse {
	author, err := s.userRepo.GetByID(ctx, post.AuthorID)
	var authorResp model.UserResponse
	if err != nil {
		log.Printf("failed to load author %d for post %d: %v", post.AuthorID, post.ID, err)
	} else {
		authorResp = author.ToResponse()
	}
	return post.ToResponse(authorResp)
}

func (s *PostService) enrichPosts(ctx context.Context, posts []*model.Post) []*model.PostResponse {
	result := make([]*model.PostResponse, 0, len(posts))
	for _, p := range posts {
		result = append(result, s.enrichPost(ctx, p))
	}
	return result
}
