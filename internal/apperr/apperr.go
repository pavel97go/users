package apperr

import "errors"

type AppError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *AppError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return e.Code
}

func New(code, message string) *AppError {
	return &AppError{Code: code, Message: message}
}

func Wrap(code string, err error) *AppError {
	return &AppError{Code: code, Message: err.Error()}
}

func Is(err, target error) bool {
	return errors.Is(err, target)
}

var (
	ErrNotFound           = New("not_found", "resource not found")
	ErrAlreadyCompleted   = New("task_already_completed", "task already completed")
	ErrAlreadyHasReferrer = New("user_already_has_referrer", "user already has a referrer")
	ErrInvalidReferrer    = New("invalid_referrer", "invalid referrer id")
	ErrInvalidInput       = New("invalid_input", "invalid input")
	ErrUnauthorized       = New("unauthorized", "unauthorized")
	ErrForbidden          = New("forbidden", "access denied")
	ErrInternal           = New("internal_error", "internal server error")
)
