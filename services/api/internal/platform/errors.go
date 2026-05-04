package platform

import (
	"fmt"
	"net/http"
)

// AppError is the base typed error for the application.
type AppError struct {
	Code          string
	StatusCode    int
	Message       string
	IsOperational bool
}

func (e *AppError) Error() string { return e.Message }

func NewNotFoundError(resource, id string) *AppError {
	return &AppError{
		Code:          "NOT_FOUND",
		StatusCode:    http.StatusNotFound,
		Message:       fmt.Sprintf("%s not found: %s", resource, id),
		IsOperational: true,
	}
}

func NewValidationError(message string) *AppError {
	return &AppError{
		Code:          "VALIDATION_ERROR",
		StatusCode:    http.StatusUnprocessableEntity,
		Message:       message,
		IsOperational: true,
	}
}

func NewUnauthorizedError(message string) *AppError {
	if message == "" {
		message = "Authentication required"
	}
	return &AppError{
		Code:          "UNAUTHORIZED",
		StatusCode:    http.StatusUnauthorized,
		Message:       message,
		IsOperational: true,
	}
}

func NewForbiddenError(message string) *AppError {
	if message == "" {
		message = "Access denied"
	}
	return &AppError{
		Code:          "FORBIDDEN",
		StatusCode:    http.StatusForbidden,
		Message:       message,
		IsOperational: true,
	}
}

func NewInternalError(message string) *AppError {
	return &AppError{
		Code:          "INTERNAL_ERROR",
		StatusCode:    http.StatusInternalServerError,
		Message:       message,
		IsOperational: false,
	}
}

// writeError writes a typed error as a structured Problem response.
func writeError(w http.ResponseWriter, err error) {
	if appErr, ok := err.(*AppError); ok {
		writeProblem(w, appErr.StatusCode, appErr.Code, appErr.Message)
		return
	}
	writeProblem(w, http.StatusInternalServerError, "Internal Error", "An unexpected error occurred")
}
