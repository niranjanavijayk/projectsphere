package config // Part of the "config" package

// Imports
import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"
)

// Config holds every setting the app needs.
type Config struct {
	AppEnv     string // Field: app env
	AppPort    string // Field: app port
	DBHost     string // Field: dbhost
	DBPort     string // Field: dbport
	DBUser     string // Field: dbuser
	DBPassword string // Field: dbpassword
	DBName     string // Field: dbname
	JWTSecret  string // Field: jwtsecret
	UploadDir  string // folder where uploaded files are stored (never inside git)
}

// Load reads settings from environment variables.
// It returns an error if a required one is missing.
func Load() (*Config, error) {
	// Build cfg
	cfg := &Config{
		AppEnv:     getEnv("APP_ENV", "development"), // Fill in app env
		AppPort:    getEnv("APP_PORT", "8080"),       // Fill in app port
		DBHost:     getEnv("DB_HOST", "localhost"),   // Fill in dbhost
		DBPort:     getEnv("DB_PORT", "5432"),        // Fill in dbport
		DBUser:     getEnv("DB_USER", ""),            // Fill in dbuser
		DBPassword: getEnv("DB_PASSWORD", ""),        // Fill in dbpassword
		DBName:     getEnv("DB_NAME", ""),            // Fill in dbname
		JWTSecret:  getEnv("JWT_SECRET", ""),         // Fill in jwtsecret
		UploadDir:  getEnv("UPLOAD_DIR", "uploads"),  // Fill in upload dir
	}

	// Keep a value in required
	required := map[string]string{
		"DB_USER":     cfg.DBUser,
		"DB_PASSWORD": cfg.DBPassword,
		"DB_NAME":     cfg.DBName,
		"JWT_SECRET":  cfg.JWTSecret,
	}

	// Repeat for each of required
	for name, value := range required {
		// Check the condition
		if value == "" {
			// Return the result
			return nil, fmt.Errorf("missing required environment variable %s", name)
		}
	}

	// Check the condition
	if len(cfg.JWTSecret) < 12 || strings.HasPrefix(cfg.JWTSecret, "change_me") {
		// Return the result
		return nil, fmt.Errorf("JWT_SECRET must be your own value of at least 12 characters")
	}

	// Return the result
	return cfg, nil
}

// DatabaseURL builds the PostgreSQL connection string.
// url.UserPassword safely escapes special characters in the password.
func (c *Config) DatabaseURL() string {
	// Build u
	u := url.URL{
		Scheme:   "postgres",                               // Fill in scheme
		User:     url.UserPassword(c.DBUser, c.DBPassword), // Fill in user
		Host:     net.JoinHostPort(c.DBHost, c.DBPort),     // Fill in host
		Path:     c.DBName,                                 // Fill in path
		RawQuery: "sslmode=disable",                        // Fill in raw query
	}

	// Return the result
	return u.String()
}

// Get env
func getEnv(key, fallback string) string {
	// Check the condition
	if value := os.Getenv(key); value != "" {
		return value // Return the result
	}
	return fallback // Return the result
}
