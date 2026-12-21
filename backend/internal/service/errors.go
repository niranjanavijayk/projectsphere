package service

import (
	"errors"

	"projectsphere/ent"
)

// Sentinel error kinds. Handlers turn each kind into one HTTP status code.
var (
	ErrNotFound  = errors.New("not found")
	ErrForbidden = errors.New("forbidden")
	ErrConflict  = errors.New("conflict")
	ErrInvalid   = errors.New("invalid input")
	ErrTooLarge  = errors.New("too large")
)

// AppError carries a safe, human-readable message plus its kind.
type AppError struct {
	Kind error
	Msg  string
}

func (e *AppError) Error() string { return e.Msg }
func (e *AppError) Unwrap() error { return e.Kind }

func notFound(msg string) error  { return &AppError{Kind: ErrNotFound, Msg: msg} }
func forbidden(msg string) error { return &AppError{Kind: ErrForbidden, Msg: msg} }
func conflict(msg string) error  { return &AppError{Kind: ErrConflict, Msg: msg} }
func invalid(msg string) error   { return &AppError{Kind: ErrInvalid, Msg: msg} }
func tooLarge(msg string) error  { return &AppError{Kind: ErrTooLarge, Msg: msg} }

// translate converts database errors into AppErrors. Unknown errors are returned
// unchanged, so the handler answers 500 and never leaks database details.
func translate(err error) error {
	if err == nil {
		return nil
	}
	var appErr *AppError
	if errors.As(err, &appErr) {
		return err
	}
	switch {
	case ent.IsNotFound(err):
		return notFound("resource not found")
	case ent.IsConstraintError(err):
		return conflict("resource already exists or is still in use")
	case ent.IsValidationError(err):
		return invalid("invalid value")
	}
	return err
}
