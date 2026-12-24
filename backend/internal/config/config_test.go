// TEST: checks settings loading

package config

import "testing"

func setValidEnv(t *testing.T) {
	t.Helper()
	t.Setenv("DB_USER", "app")
	t.Setenv("DB_PASSWORD", "secret")
	t.Setenv("DB_NAME", "appdb")
	t.Setenv("JWT_SECRET", "a-long-secret")
}

func TestLoad_UsesDefaults(t *testing.T) {
	setValidEnv(t)
	t.Setenv("APP_ENV", "")
	t.Setenv("APP_PORT", "")
	t.Setenv("DB_HOST", "")
	t.Setenv("DB_PORT", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if cfg.AppEnv != "development" || cfg.AppPort != "8080" || cfg.DBHost != "localhost" || cfg.DBPort != "5432" {
		t.Errorf("unexpected defaults: %+v", cfg)
	}
}

func TestLoad_MissingRequired(t *testing.T) {
	required := []string{"DB_USER", "DB_PASSWORD", "DB_NAME", "JWT_SECRET"}
	for _, name := range required {
		t.Run(name, func(t *testing.T) {
			setValidEnv(t)
			t.Setenv(name, "")
			if _, err := Load(); err == nil {
				t.Errorf("expected an error when %s is missing", name)
			}
		})
	}
}

func TestDatabaseURL_EscapesPassword(t *testing.T) {
	cfg := &Config{
		DBHost: "localhost", DBPort: "5432",
		DBUser: "app", DBPassword: "p@ss word", DBName: "appdb",
	}
	want := "postgres://app:p%40ss%20word@localhost:5432/appdb?sslmode=disable"
	if got := cfg.DatabaseURL(); got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
