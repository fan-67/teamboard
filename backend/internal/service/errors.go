package service

import (
	"errors"
	"net/http"
)

// DomainError carries an HTTP status code and user-facing message from the service layer.
type DomainError struct {
	Code    int
	Message string
	Err     error
}

func (e *DomainError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	if e.Err != nil {
		return e.Err.Error()
	}
	return http.StatusText(e.Code)
}

func (e *DomainError) Unwrap() error { return e.Err }

func ErrNotFound(msg string) error  { return &DomainError{Code: http.StatusNotFound, Message: msg} }
func ErrForbidden(msg string) error { return &DomainError{Code: http.StatusForbidden, Message: msg} }
func ErrValidation(msg string) error {
	return &DomainError{Code: http.StatusUnprocessableEntity, Message: msg}
}
func ErrBadRequest(msg string) error { return &DomainError{Code: http.StatusBadRequest, Message: msg} }
func ErrUnavailable(msg string) error {
	return &DomainError{Code: http.StatusServiceUnavailable, Message: msg}
}

// HTTPStatus extracts an HTTP status code and message from err.
func HTTPStatus(err error) (int, string) {
	var de *DomainError
	if errors.As(err, &de) {
		return de.Code, de.Message
	}
	return http.StatusInternalServerError, "服务器内部错误"
}
