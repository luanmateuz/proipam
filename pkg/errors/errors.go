package errors

import "fmt"

// NotFoundError represents resource not found errors
type NotFoundError struct {
	ID       int
	Resource string
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("%s with ID '%d' not found", e.Resource, e.ID)
}

func (e *NotFoundError) Code() string {
	return "NOT_FOUND"
}

func NewNotFoundError(id int, resource string) *NotFoundError {
	return &NotFoundError{
		ID:       id,
		Resource: resource,
	}
}

// InternalError represents internal system errors
type InternalError struct {
	Message string
	Cause   error
}

func (e *InternalError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("internal error: %s (caused by: %v)", e.Message, e.Cause)
	}
	return fmt.Sprintf("internal error: %s", e.Message)
}

func (e *InternalError) Code() string {
	return "INTERNAL_ERROR"
}

// NewInternalError creates a new internal error
func NewInternalError(message string, cause error) *InternalError {
	return &InternalError{
		Message: message,
		Cause:   cause,
	}
}

// ValidationError represents validation failures
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	if e.Field != "" {
		return fmt.Sprintf("validation error on field '%s': %s", e.Field, e.Message)
	}
	return fmt.Sprintf("validation error: %s", e.Message)
}

func (e *ValidationError) Code() string {
	return "VALIDATION_ERROR"
}

// NewValidationError creates a new validation error
func NewValidationError(field, message string) *ValidationError {
	return &ValidationError{
		Field:   field,
		Message: message,
	}
}
