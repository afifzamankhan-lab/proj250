package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config: backend er sob setting
type Config struct {
	Port           string
	Env            string
	FrontendURL    string
	AllowedOrigins []string
	DataDir        string
	GoogleClientID string

	// Day 6 (Afif): je CR ra nijer batch e notice dite pare.
	CRRegNos []string

	// Day 8 (Afif): admin@sust.edu account er password.
	AdminPassword string
	// TeacherPassword: course teacher account er prothom password.
	// live e khali mane TEACHER_PASSWORD (secret) set korte hobe, public default kokhono na.
	TeacherPassword string

	// Day 6 (Usama): password reset OTP mail korar SMTP setting.
	// SMTPHost khali hole OTP shudhu server log e print hoy (shudhu development e).
	SMTPHost     string
	SMTPPort     string
	SMTPUser     string
	SMTPPassword string
	SMTPFrom     string

	// database
	DatabaseURL string
	DBHost      string
	DBPort      string
	DBUser      string
	DBPassword  string
	DBName      string
	DBSSLMode   string

	// JWT security
	JWTSecret        string
	JWTRefreshSecret string
	JWTAccessExpiry  time.Duration
	JWTRefreshExpiry time.Duration

	// brute force ar rate limit
	MaxLoginAttempts    int
	LockoutDuration     time.Duration
	RateLimitAuthPerMin int
	RateLimitAPIPerMin  int
}

// Load: .env ba system environment theke setting pore
func Load() (*Config, error) {
	// .env file thakle pori (na thakle system environment)
	_ = godotenv.Load()

	accessMinutes, _ := strconv.Atoi(getEnv("JWT_ACCESS_EXPIRY_MINUTES", "15"))
	refreshDays, _ := strconv.Atoi(getEnv("JWT_REFRESH_EXPIRY_DAYS", "7"))
	maxAttempts, _ := strconv.Atoi(getEnv("MAX_LOGIN_ATTEMPTS", "5"))
	lockoutMin, _ := strconv.Atoi(getEnv("LOCKOUT_DURATION_MINUTES", "15"))
	authRate, _ := strconv.Atoi(getEnv("RATE_LIMIT_AUTH_PER_MIN", "5"))
	apiRate, _ := strconv.Atoi(getEnv("RATE_LIMIT_API_PER_MIN", "60"))

	frontendURL := getEnv("FRONTEND_URL", "http://localhost:3000")
	originsRaw := getEnv("ALLOWED_ORIGINS", "")
	origins := []string{"http://localhost:3000", "http://localhost:3001", frontendURL}
	for _, o := range strings.Split(originsRaw, ",") {
		o = strings.TrimSpace(o)
		if o != "" {
			origins = append(origins, o)
		}
	}

	cfg := &Config{
		Port:            getEnv("PORT", "8080"),
		Env:             getEnv("ENV", "development"),
		FrontendURL:     frontendURL,
		AllowedOrigins:  origins,
		DataDir:         getEnv("DATA_DIR", "data"),
		GoogleClientID:  getEnv("GOOGLE_CLIENT_ID", ""),
		CRRegNos:        splitList(getEnv("CR_REG_NOS", "2023331020")),
		AdminPassword:   getEnv("ADMIN_PASSWORD", "Admin@123"),
		TeacherPassword: getEnv("TEACHER_PASSWORD", ""),

		SMTPHost:            getEnv("SMTP_HOST", ""),
		SMTPPort:            getEnv("SMTP_PORT", "587"),
		SMTPUser:            getEnv("SMTP_USER", ""),
		SMTPPassword:        getEnv("SMTP_PASSWORD", ""),
		SMTPFrom:            getEnv("SMTP_FROM", ""),
		DatabaseURL:         firstNonEmptyEnv("NETLIFY_DB_URL", "DATABASE_URL"),
		DBHost:              getEnv("DB_HOST", "localhost"),
		DBPort:              getEnv("DB_PORT", "5432"),
		DBUser:              getEnv("DB_USER", "postgres"),
		DBPassword:          getEnv("DB_PASSWORD", "postgres"),
		DBName:              getEnv("DB_NAME", "sust_cse_portal"),
		DBSSLMode:           getEnv("DB_SSLMODE", "disable"),
		JWTSecret:           getEnv("JWT_SECRET", defaultAccessSecret),
		JWTRefreshSecret:    getEnv("JWT_REFRESH_SECRET", defaultRefreshSecret),
		JWTAccessExpiry:     time.Duration(accessMinutes) * time.Minute,
		JWTRefreshExpiry:    time.Duration(refreshDays) * 24 * time.Hour,
		MaxLoginAttempts:    maxAttempts,
		LockoutDuration:     time.Duration(lockoutMin) * time.Minute,
		RateLimitAuthPerMin: authRate,
		RateLimitAPIPerMin:  apiRate,
	}

	// default secret gula public (ei repo te i ase), egula diye jekeu valid JWT
	// banate parbe. tai production e asol secret chara chalabo na.
	if cfg.Env == "production" && (cfg.JWTSecret == defaultAccessSecret || cfg.JWTRefreshSecret == defaultRefreshSecret) {
		return nil, fmt.Errorf("JWT_SECRET and JWT_REFRESH_SECRET must be changed from their defaults in production")
	}
	if len(cfg.JWTSecret) < 32 || len(cfg.JWTRefreshSecret) < 32 {
		return nil, fmt.Errorf("JWT secrets must be at least 32 characters long")
	}

	return cfg, nil
}

const (
	defaultAccessSecret  = "sust_cse_2023_2024_secure_jwt_access_secret_key_12345"
	defaultRefreshSecret = "sust_cse_2023_2024_secure_jwt_refresh_secret_key_67890"
)

// HasDatabase: Postgres er connection string ba host deya ase kina.
func (c *Config) HasDatabase() bool {
	return c.DatabaseURL != "" || (c.DBHost != "" && c.DBHost != "localhost")
}

// DatabaseDSN: PostgreSQL connection string banay
func (c *Config) DatabaseDSN() string {
	if c.DatabaseURL != "" {
		return c.DatabaseURL
	}
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName, c.DBSSLMode)
}

func firstNonEmptyEnv(keys ...string) string {
	for _, k := range keys {
		if val, ok := os.LookupEnv(k); ok && strings.TrimSpace(val) != "" {
			return strings.TrimSpace(val)
		}
	}
	return ""
}

// splitList: "a, b,c" ke []string{"a","b","c"} banay (khali gula bad).
func splitList(raw string) []string {
	var out []string
	for _, item := range strings.Split(raw, ",") {
		if item = strings.TrimSpace(item); item != "" {
			out = append(out, item)
		}
	}
	return out
}

func getEnv(key, defaultVal string) string {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		return val
	}
	return defaultVal
}
