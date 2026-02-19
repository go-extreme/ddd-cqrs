package errors

type ErrorType string

const (
	BadRequest  ErrorType = "BadRequest"
	Conflict    ErrorType = "Conflict"
	NotFound    ErrorType = "NotFound"
	Validation  ErrorType = "Validation"
	Unexpected  ErrorType = "Unexpected"
)

type DomainError struct {
	Type      ErrorType
	ErrorCode string
	Message   string
	Errors    []string
}

func (e *DomainError) Error() string {
	return e.Message
}

func NewBadRequest(message string, errors ...string) *DomainError {
	if message == "" {
		message = "Invalid request or parameters."
	}
	return &DomainError{Type: BadRequest, ErrorCode: "BAD_REQUEST_ERROR", Message: message, Errors: errors}
}

func NewConflict(message string, errors ...string) *DomainError {
	if message == "" {
		message = "The data provided conflicts with existing data."
	}
	return &DomainError{Type: Conflict, ErrorCode: "CONFLICT_ERROR", Message: message, Errors: errors}
}

func NewNotFound(message string, errors ...string) *DomainError {
	if message == "" {
		message = "The requested item could not be found."
	}
	return &DomainError{Type: NotFound, ErrorCode: "NOTFOUND_ERROR", Message: message, Errors: errors}
}

func NewValidation(message string, errors ...string) *DomainError {
	if message == "" {
		message = "Validation Failed."
	}
	return &DomainError{Type: Validation, ErrorCode: "VALIDATION_ERROR", Message: message, Errors: errors}
}

func NewUnexpected(message string, errors ...string) *DomainError {
	if message == "" {
		message = "Unexpected error happened."
	}
	return &DomainError{Type: Unexpected, ErrorCode: "UNEXPECTED_ERROR", Message: message, Errors: errors}
}
