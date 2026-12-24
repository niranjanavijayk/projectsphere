// TEST: checks database connection

package database

import (
	"context"
	"testing"
)

func TestOpen_FailsWhenDatabaseUnreachable(t *testing.T) {
	// Port 1 has nothing listening, so the connection must fail fast.
	_, err := Open(context.Background(), "postgres://u:p@127.0.0.1:1/none?sslmode=disable&connect_timeout=2")
	if err == nil {
		t.Fatal("expected an error for an unreachable database")
	}
}
