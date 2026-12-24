// TEST: checks error mapping

package service

import (
	"errors"
	"testing"

	"projectsphere/ent"
)

func TestTranslate_MapsKinds(t *testing.T) {
	if translate(nil) != nil {
		t.Fatal("nil must stay nil")
	}
	if err := translate(&ent.NotFoundError{}); !errors.Is(err, ErrNotFound) {
		t.Errorf("NotFoundError -> %v, want ErrNotFound", err)
	}
	if err := translate(&ent.ConstraintError{}); !errors.Is(err, ErrConflict) {
		t.Errorf("ConstraintError -> %v, want ErrConflict", err)
	}
	plain := errors.New("db exploded")
	if err := translate(plain); err != plain {
		t.Error("unknown errors must pass through unchanged (handler answers 500)")
	}
}

func TestAppError_KeepsKindAndMessage(t *testing.T) {
	err := forbidden("nope")
	if !errors.Is(err, ErrForbidden) {
		t.Fatal("kind lost")
	}
	if err.Error() != "nope" {
		t.Fatalf("message = %q", err.Error())
	}
	if translate(err) != err {
		t.Error("translate must not rewrap an AppError")
	}
}
