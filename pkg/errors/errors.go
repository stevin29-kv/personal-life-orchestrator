package errors

// Error represents a repository error
type Error struct {
	Message string
}

func (e *Error) Error() string {
	return e.Message
}

// Common repository errors
var (
	ErrNotFound = &Error{Message: "resource not found"}
	ErrExists   = &Error{Message: "resource already exists"}
)

// Service-specific errors can be created as needed
// Example:
// var ErrUserNotFound = &Error{Message: "user not found"}
// var ErrEmailExists = &Error{Message: "email already exists"}
