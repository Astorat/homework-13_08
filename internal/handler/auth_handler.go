package handler

import (
	"blog-api/internal/middleware"
	"blog-api/internal/model"
	"blog-api/internal/service"
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

type AuthHandler struct {
	userService *service.UserService
}

func NewAuthHandler(userService *service.UserService) *AuthHandler {
	return &AuthHandler{
		userService: userService,
	}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req model.UserCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	tokenResp, err := h.userService.Register(r.Context(), &req)
	if err != nil {
		handleServiceError(w, err, "Failed to register user")
		return
	}

	writeJSON(w, http.StatusCreated, tokenResp)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req model.UserLoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	tokenResp, err := h.userService.Login(r.Context(), &req)
	if err != nil {
		handleServiceError(w, err, "Failed to login")
		return
	}

	writeJSON(w, http.StatusOK, tokenResp)
}

// handleServiceError maps service-layer errors to proper HTTP status codes.
// Validation errors -> 400, domain sentinel errors -> their specific codes,
// anything else -> 500 with a neutral message (details logged, not leaked).
func handleServiceError(w http.ResponseWriter, err error, fallbackMsg string) {
	var valErr *service.ValidationError
	if errors.As(err, &valErr) {
		writeError(w, valErr.Message, http.StatusBadRequest)
		return
	}

	switch {
	case errors.Is(err, service.ErrUserAlreadyExists):
		writeError(w, "User already exists", http.StatusConflict)
	case errors.Is(err, service.ErrInvalidCredentials):
		writeError(w, "Invalid email or password", http.StatusUnauthorized)
	case errors.Is(err, service.ErrPostNotFound), errors.Is(err, service.ErrPostNotExists),
		errors.Is(err, service.ErrCommentNotFound), errors.Is(err, service.ErrUserNotFound):
		writeError(w, "Resource not found", http.StatusNotFound)
	case errors.Is(err, service.ErrForbidden):
		writeError(w, "You do not have permission to perform this action", http.StatusForbidden)
	default:
		log.Printf("internal error: %v", err)
		writeError(w, fallbackMsg, http.StatusInternalServerError)
	}
}

func writeError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(model.ErrorResponse{Error: message})
}

func writeJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

func getUserIDFromContext(ctx context.Context) (int, bool) {
	return middleware.GetUserIDFromContext(ctx)
}
