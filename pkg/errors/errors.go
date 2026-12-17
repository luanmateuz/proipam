package errors

import "fmt"

// NotFoundError represents resource not found errors.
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

// InternalError represents internal system errors.
type InternalError struct {
	Message string
	Cause   error
}

func (e *InternalError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("internal error: %s (caused by: %v)", e.Message, e.Cause)
	}
	return "internal error: " + e.Message
}

func (e *InternalError) Code() string {
	return "INTERNAL_ERROR"
}

// Unwrap exposes the cause to errors.Is and errors.As.
func (e *InternalError) Unwrap() error {
	return e.Cause
}

// NewInternalError creates a new internal error.
func NewInternalError(message string, cause error) *InternalError {
	return &InternalError{
		Message: message,
		Cause:   cause,
	}
}

// ValidationError represents validation failures.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	if e.Field != "" {
		return fmt.Sprintf("validation error on field '%s': %s", e.Field, e.Message)
	}
	return "validation error: " + e.Message
}

func (e *ValidationError) Code() string {
	return "VALIDATION_ERROR"
}

// NewValidationError creates a new validation error.
func NewValidationError(field, message string) *ValidationError {
	return &ValidationError{
		Field:   field,
		Message: message,
	}
}

// ConflictError represents conflicts with existing resources.
type ConflictError struct {
	Resource string
	Message  string
}

func (e *ConflictError) Error() string {
	return fmt.Sprintf("conflict with %s: %s", e.Resource, e.Message)
}

func (e *ConflictError) Code() string {
	return "CONFLICT"
}

// NewConflictError creates a new conflict error.
func NewConflictError(resource, message string) *ConflictError {
	return &ConflictError{
		Resource: resource,
		Message:  message,
	}
}

// CoreRuleError represents core rule violations.
type CoreRuleError struct {
	Rule    string
	Message string
}

func (e *CoreRuleError) Error() string {
	if e.Rule != "" {
		return fmt.Sprintf("core rule violation (%s): %s", e.Rule, e.Message)
	}
	return "core rule violation: " + e.Message
}

func (e *CoreRuleError) Code() string {
	return "CORE_RULE_ERROR"
}

// NewCoreRuleError creates a new core rule error.
func NewCoreRuleError(rule, message string) *CoreRuleError {
	return &CoreRuleError{
		Rule:    rule,
		Message: message,
	}
}

// UnauthorizedError represents a missing or invalid credential.
type UnauthorizedError struct {
	Message string
}

func (e *UnauthorizedError) Error() string {
	return "unauthorized: " + e.Message
}

func (e *UnauthorizedError) Code() string {
	return "UNAUTHORIZED"
}

// NewUnauthorizedError creates a new unauthorized error.
func NewUnauthorizedError(message string) *UnauthorizedError {
	return &UnauthorizedError{Message: message}
}

// ForbiddenError represents a valid credential that is not allowed to do operation.
type ForbiddenError struct {
	Message string
}

func (e *ForbiddenError) Error() string {
	return "forbidden: " + e.Message
}

func (e *ForbiddenError) Code() string {
	return "FORBIDDEN"
}

// NewForbiddenError creates a new forbidden error.
func NewForbiddenError(message string) *ForbiddenError {
	return &ForbiddenError{Message: message}
}
