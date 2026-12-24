package service // Part of the "service" package

// Imports
import (
	"errors"

	// Imports
	"projectsphere/ent"
)

// Sentinel error kinds. Handlers turn each kind into one HTTP status code.
var (
	ErrNotFound = errors.New("not found")

	// Err forbidden comes from new
	ErrForbidden = errors.New("forbidden")
	ErrConflict  = errors.New("conflict")
	ErrInvalid   = errors.New("invalid input")
	ErrTooLarge  = errors.New("too large")
)

// AppError carries a safe, human-readable message plus its kind.
type AppError struct {
	Kind error  // Field: kind
	Msg  string // Field: msg
}

// Error
func (e *AppError) Error() string { return e.Msg }

// Unwrap
func (e *AppError) Unwrap() error { return e.Kind }

// Not found
func notFound(msg string) error { return &AppError{Kind: ErrNotFound, Msg: msg} }

// Forbidden
func forbidden(msg string) error { return &AppError{Kind: ErrForbidden, Msg: msg} }

// Conflict
func conflict(msg string) error { return &AppError{Kind: ErrConflict, Msg: msg} }

// Invalid
func invalid(msg string) error { return &AppError{Kind: ErrInvalid, Msg: msg} }

// Too large
func tooLarge(msg string) error { return &AppError{Kind: ErrTooLarge, Msg: msg} }

// translate converts database errors into AppErrors. Unknown errors are returned
// unchanged, so the handler answers 500 and never leaks database details.
func translate(err error) error {
	// Check the condition
	if err == nil {
		return nil // Finished with no error
	}
	var appErr *AppError

	// Check the condition
	if errors.As(err, &appErr) {
		return err // Return the error to the caller
	}

	// Choose one case
	switch {
	// When this case matches
	case ent.IsNotFound(err):
		// Stop with a "not found" error
		return notFound("resource not found")

	// When this case matches
	case ent.IsConstraintError(err):
		// Stop with a "conflict" error
		return conflict("resource already exists or is still in use")

	// When this case matches
	case ent.IsValidationError(err):
		// Stop with a "invalid" error
		return invalid("invalid value")
	}
	return err // Return the error to the caller
}
