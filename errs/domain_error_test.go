package errs

import (
	"net/http"
	"testing"
)

func TestNewBadRequest(t *testing.T) {
	t.Run("with custom message", func(t *testing.T) {
		err := NewBadRequest("custom message")
		assertError(t, err, BadRequest, "BAD_REQUEST_ERROR", "custom message", http.StatusBadRequest, 0)
	})

	t.Run("with default message", func(t *testing.T) {
		err := NewBadRequest("")
		assertError(t, err, BadRequest, "BAD_REQUEST_ERROR", "Invalid request or parameters.", http.StatusBadRequest, 0)
	})

	t.Run("with errors", func(t *testing.T) {
		err := NewBadRequest("message", "error1", "error2")
		assertError(t, err, BadRequest, "BAD_REQUEST_ERROR", "message", http.StatusBadRequest, 2)
	})
}

func TestNewConflict(t *testing.T) {
	t.Run("with custom message", func(t *testing.T) {
		err := NewConflict("custom message")
		assertError(t, err, Conflict, "CONFLICT_ERROR", "custom message", http.StatusConflict, 0)
	})

	t.Run("with default message", func(t *testing.T) {
		err := NewConflict("")
		assertError(t, err, Conflict, "CONFLICT_ERROR", "The data provided conflicts with existing data.", http.StatusConflict, 0)
	})
}

func TestNewNotFound(t *testing.T) {
	t.Run("with custom message", func(t *testing.T) {
		err := NewNotFound("custom message")
		assertError(t, err, NotFound, "NOTFOUND_ERROR", "custom message", http.StatusNotFound, 0)
	})

	t.Run("with default message", func(t *testing.T) {
		err := NewNotFound("")
		assertError(t, err, NotFound, "NOTFOUND_ERROR", "The requested item could not be found.", http.StatusNotFound, 0)
	})
}

func TestNewValidation(t *testing.T) {
	t.Run("with custom message", func(t *testing.T) {
		err := NewValidation("custom message")
		assertError(t, err, Validation, "VALIDATION_ERROR", "custom message", http.StatusUnprocessableEntity, 0)
	})

	t.Run("with default message", func(t *testing.T) {
		err := NewValidation("")
		assertError(t, err, Validation, "VALIDATION_ERROR", "Validation Failed.", http.StatusUnprocessableEntity, 0)
	})
}

func TestNewUnexpected(t *testing.T) {
	t.Run("with custom message", func(t *testing.T) {
		err := NewUnexpected("custom message")
		assertError(t, err, Unexpected, "UNEXPECTED_ERROR", "custom message", http.StatusInternalServerError, 0)
	})

	t.Run("with default message", func(t *testing.T) {
		err := NewUnexpected("")
		assertError(t, err, Unexpected, "UNEXPECTED_ERROR", "Unexpected error happened.", http.StatusInternalServerError, 0)
	})
}

func TestNewUnauthorized(t *testing.T) {
	err := NewUnauthorized("")
	assertError(t, err, Unauthorized, "UNAUTHORIZED_ERROR", "Unauthorized action.", http.StatusForbidden, 0)
}

func TestNewUnauthenticated(t *testing.T) {
	err := NewUnauthenticated("")
	assertError(t, err, Unauthenticated, "UNAUTHENTICATED_ERROR", "Authentication credentials are missing or invalid.", http.StatusUnauthorized, 0)
}

func TestNewForbidden(t *testing.T) {
	err := NewForbidden("")
	assertError(t, err, Forbidden, "FORBIDDEN_ERROR", "You don't have permission to access this resource.", http.StatusForbidden, 0)
}

func TestNewTooManyRequests(t *testing.T) {
	err := NewTooManyRequests("")
	assertError(t, err, TooManyRequests, "TOO_MANY_REQUESTS_ERROR", "Rate limit exceeded.", http.StatusTooManyRequests, 0)
}

func TestNewServiceUnavailable(t *testing.T) {
	err := NewServiceUnavailable("")
	assertError(t, err, ServiceUnavailable, "SERVICE_UNAVAILABLE_ERROR", "Service is temporarily unavailable.", http.StatusServiceUnavailable, 0)
}

func TestNewGatewayTimeout(t *testing.T) {
	err := NewGatewayTimeout("")
	assertError(t, err, GatewayTimeout, "GATEWAY_TIMEOUT_ERROR", "Gateway timeout occurred.", http.StatusGatewayTimeout, 0)
}

func TestError_Error(t *testing.T) {
	err := NewBadRequest("test message")
	if err.Error() != "test message" {
		t.Errorf("expected 'test message', got '%s'", err.Error())
	}
}

func TestNewCustomError(t *testing.T) {
	t.Run("without options", func(t *testing.T) {
		err := NewCustomError(BadRequest, "custom error")
		if err.Type != BadRequest {
			t.Errorf("expected type BadRequest, got %s", err.Type)
		}
		if err.Message != "custom error" {
			t.Errorf("expected message 'custom error', got '%s'", err.Message)
		}
		if err.Code != http.StatusInternalServerError {
			t.Errorf("expected code 500, got %d", err.Code)
		}
	})

	t.Run("with WithErrorCode option", func(t *testing.T) {
		err := NewCustomError(BadRequest, "custom error", WithErrorCode("CUSTOM_CODE"))
		if err.ErrorCode != "CUSTOM_CODE" {
			t.Errorf("expected error code 'CUSTOM_CODE', got '%s'", err.ErrorCode)
		}
	})

	t.Run("with WithHTTPCode option", func(t *testing.T) {
		err := NewCustomError(BadRequest, "custom error", WithHTTPCode(418))
		if err.Code != 418 {
			t.Errorf("expected code 418, got %d", err.Code)
		}
	})

	t.Run("with multiple options", func(t *testing.T) {
		err := NewCustomError(
			Conflict,
			"custom error",
			WithErrorCode("CUSTOM_CODE"),
			WithHTTPCode(418),
		)
		if err.Type != Conflict {
			t.Errorf("expected type Conflict, got %s", err.Type)
		}
		if err.ErrorCode != "CUSTOM_CODE" {
			t.Errorf("expected error code 'CUSTOM_CODE', got '%s'", err.ErrorCode)
		}
		if err.Code != 418 {
			t.Errorf("expected code 418, got %d", err.Code)
		}
	})
}

func TestErrorOption_Extensibility(t *testing.T) {
	// Custom option to demonstrate extensibility
	withErrors := func(errors ...string) ErrorOption {
		return func(e *Error) {
			e.Errors = errors
		}
	}

	err := NewCustomError(
		BadRequest,
		"test",
		WithErrorCode("TEST"),
		withErrors("error1", "error2"),
	)

	if len(err.Errors) != 2 {
		t.Errorf("expected 2 errors, got %d", len(err.Errors))
	}
}

func TestNewErrorType(t *testing.T) {
	customType := NewErrorType("RateLimited")
	err := NewCustomError(
		customType,
		"Too many requests",
		WithErrorCode("RATE_LIMIT"),
		WithHTTPCode(429),
	)

	if err.Type != customType {
		t.Errorf("expected type %s, got %s", customType, err.Type)
	}
	if err.Code != 429 {
		t.Errorf("expected code 429, got %d", err.Code)
	}
}

func assertError(t *testing.T, err *Error, expectedType ErrorType, expectedCode, expectedMsg string, expectedHTTPCode, expectedErrorsLen int) {
	t.Helper()
	if err.Type != expectedType {
		t.Errorf("expected type %s, got %s", expectedType, err.Type)
	}
	if err.ErrorCode != expectedCode {
		t.Errorf("expected error code '%s', got '%s'", expectedCode, err.ErrorCode)
	}
	if err.Message != expectedMsg {
		t.Errorf("expected message '%s', got '%s'", expectedMsg, err.Message)
	}
	if err.Code != expectedHTTPCode {
		t.Errorf("expected HTTP code %d, got %d", expectedHTTPCode, err.Code)
	}
	if len(err.Errors) != expectedErrorsLen {
		t.Errorf("expected %d errors, got %d", expectedErrorsLen, len(err.Errors))
	}
}
