package errs

import "net/http"

type ErrorType string

const (
	BadRequest         ErrorType = "BadRequest"
	Unauthenticated    ErrorType = "Unauthenticated"
	Unauthorized       ErrorType = "Unauthorized"
	Forbidden          ErrorType = "Forbidden"
	NotFound           ErrorType = "NotFound"
	Conflict           ErrorType = "Conflict"
	Validation         ErrorType = "Validation"
	TooManyRequests    ErrorType = "TooManyRequests"
	Unexpected         ErrorType = "Unexpected"
	ServiceUnavailable ErrorType = "ServiceUnavailable"
	GatewayTimeout     ErrorType = "GatewayTimeout"
)

// NewErrorType creates a custom error type for extension
func NewErrorType(name string) ErrorType {
	return ErrorType(name)
}

type Error struct {
	Type      ErrorType
	ErrorCode string
	Message   string
	Errors    []string
	Code      int
}

func (e *Error) Error() string {
	return e.Message
}

// ErrorOption allows extending error creation without modifying the struct
type ErrorOption func(*Error)

// WithErrorCode sets a custom error code
func WithErrorCode(code string) ErrorOption {
	return func(e *Error) {
		e.ErrorCode = code
	}
}

// WithHTTPCode sets a custom HTTP status code
func WithHTTPCode(code int) ErrorOption {
	return func(e *Error) {
		e.Code = code
	}
}

func NewBadRequest(message string, errors ...string) *Error {
	return newError(BadRequest, "BAD_REQUEST_ERROR", message, "Invalid request or parameters.", http.StatusBadRequest, errors)
}

func NewUnauthenticated(message string, errors ...string) *Error {
	return newError(Unauthenticated, "UNAUTHENTICATED_ERROR", message, "Authentication credentials are missing or invalid.", http.StatusUnauthorized, errors)
}

func NewUnauthorized(message string, errors ...string) *Error {
	return newError(Unauthorized, "UNAUTHORIZED_ERROR", message, "Unauthorized action.", http.StatusForbidden, errors)
}

func NewForbidden(message string, errors ...string) *Error {
	return newError(Forbidden, "FORBIDDEN_ERROR", message, "You don't have permission to access this resource.", http.StatusForbidden, errors)
}

func NewNotFound(message string, errors ...string) *Error {
	return newError(NotFound, "NOTFOUND_ERROR", message, "The requested item could not be found.", http.StatusNotFound, errors)
}

func NewConflict(message string, errors ...string) *Error {
	return newError(Conflict, "CONFLICT_ERROR", message, "The data provided conflicts with existing data.", http.StatusConflict, errors)
}

func NewValidation(message string, errors ...string) *Error {
	return newError(Validation, "VALIDATION_ERROR", message, "Validation Failed.", http.StatusUnprocessableEntity, errors)
}

func NewTooManyRequests(message string, errors ...string) *Error {
	return newError(TooManyRequests, "TOO_MANY_REQUESTS_ERROR", message, "Rate limit exceeded.", http.StatusTooManyRequests, errors)
}

func NewUnexpected(message string, errors ...string) *Error {
	return newError(Unexpected, "UNEXPECTED_ERROR", message, "Unexpected error happened.", http.StatusInternalServerError, errors)
}

func NewServiceUnavailable(message string, errors ...string) *Error {
	return newError(ServiceUnavailable, "SERVICE_UNAVAILABLE_ERROR", message, "Service is temporarily unavailable.", http.StatusServiceUnavailable, errors)
}

func NewGatewayTimeout(message string, errors ...string) *Error {
	return newError(GatewayTimeout, "GATEWAY_TIMEOUT_ERROR", message, "Gateway timeout occurred.", http.StatusGatewayTimeout, errors)
}

// newError is a helper to create errors with optional extensions
func newError(errType ErrorType, errCode, message, defaultMsg string, httpCode int, errors []string) *Error {
	if message == "" {
		message = defaultMsg
	}
	return &Error{
		Type:      errType,
		ErrorCode: errCode,
		Message:   message,
		Errors:    errors,
		Code:      httpCode,
	}
}

// NewCustomError creates a custom error with options
func NewCustomError(errType ErrorType, message string, opts ...ErrorOption) *Error {
	err := &Error{
		Type:    errType,
		Message: message,
		Code:    http.StatusInternalServerError,
	}
	for _, opt := range opts {
		opt(err)
	}
	return err
}
