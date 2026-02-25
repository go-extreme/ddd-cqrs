package errors

import "net/http"

type ErrorType string

const (
	BadRequest ErrorType = "BadRequest"
	Conflict   ErrorType = "Conflict"
	NotFound   ErrorType = "NotFound"
	Validation ErrorType = "Validation"
	Unexpected ErrorType = "Unexpected"
)

// NewErrorType creates a custom error type for extension
func NewErrorType(name string) ErrorType {
	return ErrorType(name)
}

type DomainError struct {
	Type      ErrorType
	ErrorCode string
	Message   string
	Errors    []string
	Code      int
}

func (e *DomainError) Error() string {
	return e.Message
}

// ErrorOption allows extending error creation without modifying the struct
type ErrorOption func(*DomainError)

// WithErrorCode sets a custom error code
func WithErrorCode(code string) ErrorOption {
	return func(e *DomainError) {
		e.ErrorCode = code
	}
}

// WithHTTPCode sets a custom HTTP status code
func WithHTTPCode(code int) ErrorOption {
	return func(e *DomainError) {
		e.Code = code
	}
}

func NewBadRequest(message string, errors ...string) *DomainError {
	return newError(BadRequest, "BAD_REQUEST_ERROR", message, "Invalid request or parameters.", http.StatusBadRequest, errors)
}

func NewConflict(message string, errors ...string) *DomainError {
	return newError(Conflict, "CONFLICT_ERROR", message, "The data provided conflicts with existing data.", http.StatusConflict, errors)
}

func NewNotFound(message string, errors ...string) *DomainError {
	return newError(NotFound, "NOTFOUND_ERROR", message, "The requested item could not be found.", http.StatusNotFound, errors)
}

func NewValidation(message string, errors ...string) *DomainError {
	return newError(Validation, "VALIDATION_ERROR", message, "Validation Failed.", http.StatusUnprocessableEntity, errors)
}

func NewUnexpected(message string, errors ...string) *DomainError {
	return newError(Unexpected, "UNEXPECTED_ERROR", message, "Unexpected error happened.", http.StatusInternalServerError, errors)
}

// newError is a helper to create errors with optional extensions
func newError(errType ErrorType, errCode, message, defaultMsg string, httpCode int, errors []string) *DomainError {
	if message == "" {
		message = defaultMsg
	}
	return &DomainError{
		Type:      errType,
		ErrorCode: errCode,
		Message:   message,
		Errors:    errors,
		Code:      httpCode,
	}
}

// NewCustomError creates a custom error with options
func NewCustomError(errType ErrorType, message string, opts ...ErrorOption) *DomainError {
	err := &DomainError{
		Type:    errType,
		Message: message,
		Code:    http.StatusInternalServerError,
	}
	for _, opt := range opts {
		opt(err)
	}
	return err
}
