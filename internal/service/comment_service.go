package service

import (
	"blog-api/internal/model"
	"blog-api/internal/repository"
	"context"
	"log"
)

type CommentService struct {
	commentRepo repository.CommentRepository
	postRepo    repository.PostRepository
	userRepo    repository.UserRepository
}

func NewCommentService(
	commentRepo repository.CommentRepository,
	postRepo repository.PostRepository,
	userRepo repository.UserRepository,
) *CommentService {
	return &CommentService{
		commentRepo: commentRepo,
		postRepo:    postRepo,
		userRepo:    userRepo,
	}
}

func (s *CommentService) Create(ctx context.Context, userID int, req *model.CommentCreateRequest) (*model.CommentResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, NewValidationError(err.Error())
	}

	exists, err := s.postRepo.Exists(ctx, req.PostID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrPostNotExists
	}

	comment := &model.Comment{
		Content:  req.Content,
		PostID:   req.PostID,
		AuthorID: userID,
	}

	if err := s.commentRepo.Create(ctx, comment); err != nil {
		return nil, err
	}

	return s.enrichComment(ctx, comment), nil
}

func (s *CommentService) GetByPost(ctx context.Context, postID int, limit, offset int) ([]*model.CommentResponse, int, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	exists, err := s.postRepo.Exists(ctx, postID)
	if err != nil {
		return nil, 0, err
	}
	if !exists {
		return nil, 0, ErrPostNotExists
	}

	comments, err := s.commentRepo.GetByPostID(ctx, postID, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	total, err := s.commentRepo.GetCountByPostID(ctx, postID)
	if err != nil {
		return nil, 0, err
	}

	return s.enrichComments(ctx, comments), total, nil
}

func (s *CommentService) enrichComment(ctx context.Context, comment *model.Comment) *model.CommentResponse {
	author, err := s.userRepo.GetByID(ctx, comment.AuthorID)
	var authorResp model.UserResponse
	if err != nil {
		log.Printf("failed to load author %d for comment %d: %v", comment.AuthorID, comment.ID, err)
	} else {
		authorResp = author.ToResponse()
	}
	return comment.ToResponse(authorResp)
}

func (s *CommentService) enrichComments(ctx context.Context, comments []*model.Comment) []*model.CommentResponse {
	result := make([]*model.CommentResponse, 0, len(comments))
	for _, c := range comments {
		result = append(result, s.enrichComment(ctx, c))
	}
	return result
}
