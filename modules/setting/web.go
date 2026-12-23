package setting

import (
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/mail"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/datvtph41107/bescom/modules/log"
)

// Additional HTTP write budget beyond the configured SMTP timeout.
const httpWriteAllowance = 15 * time.Second

type GoogleConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURI  string
}

type SMTPConfig struct {
	Host     string
	Port     string
	From     string
	TLSMode  string
	Username string
	Password string
	Timeout  time.Duration
}

type WebConfig struct {
	Environment       string
	LogLevel          log.Level
	EnvFile           string
	WriteTimeout      time.Duration
	TrustedProxyIP    net.IP
	Addr              string
	ReadHeaderTimeout time.Duration
	IdleTimeout       time.Duration
	ShutdownTimeout   time.Duration

	DatabaseURL      string
	DBConnectTimeout time.Duration
	DBQueryTimeout   time.Duration

	SMTP                  SMTPConfig
	AuthKey               []byte
	PasswordBlocklistFile string
	Google                GoogleConfig
	FrontendURL           string
}

func LoadWebConfig() (WebConfig, error) {
	e, path, err := readDotEnv()
	if err != nil {
		return WebConfig{}, err
	}

	cfg := WebConfig{
		EnvFile:               path,
		Environment:           e.get("APP_ENV"),
		PasswordBlocklistFile: e.get("PASSWORD_BLOCKLIST_FILE"),
		Addr:                  "127.0.0.1:8080",
	}

	switch cfg.Environment {
	case "":
		cfg.Environment = "local"
	case "local", "dev", "production":
	default:
		return WebConfig{}, errors.New("APP_ENV must be local, dev or production")
	}
	cfg.LogLevel, err = e.logLevelEnv()
	if err != nil {
		return WebConfig{}, err
	}

	if value, ok := e.lookup("HTTP_ADDR"); ok {
		cfg.Addr = value
	}

	_, port, err := net.SplitHostPort(cfg.Addr)
	if err != nil {
		return WebConfig{}, fmt.Errorf(
			"HTTP_ADDR must be host:port: %w", err,
		)
	}

	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return WebConfig{}, errors.New(
			"HTTP_ADDR must use a numeric port from 1 to 65535",
		)
	}

	cfg.ReadHeaderTimeout, err = e.durationEnv(
		"HTTP_READ_HEADER_TIMEOUT", 5*time.Second,
	)
	if err != nil {
		return WebConfig{}, err
	}

	cfg.IdleTimeout, err = e.durationEnv(
		"HTTP_IDLE_TIMEOUT", 60*time.Second,
	)
	if err != nil {
		return WebConfig{}, err
	}

	cfg.ShutdownTimeout, err = e.durationEnv(
		"HTTP_SHUTDOWN_TIMEOUT", 10*time.Second,
	)
	if err != nil {
		return WebConfig{}, err
	}

	cfg.DatabaseURL = e.get("DATABASE_URL")
	if strings.TrimSpace(cfg.DatabaseURL) == "" {
		return WebConfig{}, errors.New("DATABASE_URL is required")
	}

	cfg.DBConnectTimeout, err = e.durationEnv(
		"DB_CONNECT_TIMEOUT", 5*time.Second,
	)
	if err != nil {
		return WebConfig{}, err
	}

	cfg.DBQueryTimeout, err = e.durationEnv(
		"DB_QUERY_TIMEOUT", 2*time.Second,
	)
	if err != nil {
		return WebConfig{}, err
	}

	cfg.SMTP = SMTPConfig{
		Host:     e.get("SMTP_HOST"),
		Port:     e.get("SMTP_PORT"),
		From:     e.get("SMTP_FROM"),
		TLSMode:  e.get("SMTP_TLS_MODE"),
		Username: e.get("SMTP_USERNAME"),
		Password: e.get("SMTP_PASSWORD"),
	}

	if cfg.SMTP.Host == "" {
		return WebConfig{}, errors.New("SMTP_HOST is required")
	}

	portNumber, err := strconv.Atoi(cfg.SMTP.Port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		return WebConfig{}, errors.New("invalid SMTP_PORT")
	}

	// Preserve existing Gmail configuration when migrating an older .env.
	if cfg.SMTP.TLSMode == "" {
		cfg.SMTP.TLSMode = "implicit"
	}
	if cfg.SMTP.From == "" && (cfg.SMTP.TLSMode == "implicit" || cfg.SMTP.TLSMode == "starttls") {
		cfg.SMTP.From = cfg.SMTP.Username
	}
	sender, err := mail.ParseAddress(cfg.SMTP.From)
	if err != nil || sender.Address != cfg.SMTP.From || strings.ContainsAny(cfg.SMTP.From, "\r\n") {
		return WebConfig{}, errors.New("invalid SMTP_FROM")
	}
	switch cfg.SMTP.TLSMode {
	case "none":
		ip := net.ParseIP(cfg.SMTP.Host)
		if ip == nil || !ip.IsLoopback() {
			return WebConfig{}, errors.New("plaintext SMTP requires a loopback IP")
		}
		if cfg.SMTP.Username != "" || cfg.SMTP.Password != "" {
			return WebConfig{}, errors.New("plaintext SMTP must not use credentials")
		}
	case "implicit", "starttls":
		if cfg.SMTP.Username == "" || cfg.SMTP.Password == "" {
			return WebConfig{}, errors.New("SMTP credentials are required")
		}
	default:
		return WebConfig{}, errors.New("invalid SMTP_TLS_MODE")
	}

	cfg.SMTP.Timeout, err = e.durationEnv(
		"SMTP_TIMEOUT", 10*time.Second,
	)
	if err != nil {
		return WebConfig{}, err
	}

	// http.Server.WriteTimeout must remain positive after adding its allowance.
	if cfg.SMTP.Timeout > time.Duration(1<<63-1)-httpWriteAllowance {
		return WebConfig{}, errors.New("SMTP_TIMEOUT exceeds the HTTP write timeout range")
	}

	cfg.WriteTimeout = cfg.SMTP.Timeout + httpWriteAllowance
	cfg.AuthKey, err = hex.DecodeString(e.get("AUTH_OTP_KEY"))
	if err != nil || len(cfg.AuthKey) != 32 {
		return WebConfig{}, errors.New("AUTH_OTP_KEY must contain 32 random bytes encoded as 64 hex characters")
	}

	cfg.Google = GoogleConfig{
		ClientID:     e.get("GOOGLE_CLIENT_ID"),
		ClientSecret: e.get("GOOGLE_CLIENT_SECRET"),
		RedirectURI:  e.get("GOOGLE_REDIRECT_URI"),
	}
	if cfg.Google.ClientID != "" || cfg.Google.ClientSecret != "" || cfg.Google.RedirectURI != "" {
		u, err := url.Parse(cfg.Google.RedirectURI)
		if err != nil || u.Hostname() == "" || u.User != nil || u.Fragment != "" || u.RawQuery != "" ||
			(u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1" || u.Hostname() == "::1"))) ||
			cfg.Google.ClientID == "" || cfg.Google.ClientSecret == "" {
			return WebConfig{}, errors.New("configure GOOGLE_CLIENT_ID, GOOGLE_CLIENT_SECRET and a valid GOOGLE_REDIRECT_URI together")
		}
	}

	cfg.FrontendURL = e.get("FRONTEND_URL")
	frontendExplicit := cfg.FrontendURL != ""
	if !frontendExplicit {
		cfg.FrontendURL = "http://localhost:3000"
	}
	origin, err := url.Parse(cfg.FrontendURL)
	if err != nil || origin.Hostname() == "" || origin.User != nil || origin.RawQuery != "" || origin.Fragment != "" || (origin.Path != "" && origin.Path != "/") || (origin.Scheme != "https" && !(origin.Scheme == "http" && (origin.Hostname() == "localhost" || origin.Hostname() == "127.0.0.1" || origin.Hostname() == "::1"))) {
		return WebConfig{}, errors.New("FRONTEND_URL must be an HTTPS origin or loopback HTTP origin")
	}
	cfg.FrontendURL = strings.TrimRight(cfg.FrontendURL, "/")
	if cfg.Environment != "local" {
		cfg.TrustedProxyIP = net.ParseIP(e.get("TRUSTED_PROXY_IP"))
		if cfg.TrustedProxyIP == nil || !cfg.TrustedProxyIP.IsLoopback() {
			return WebConfig{}, errors.New("deployed environment requires TRUSTED_PROXY_IP as exact loopback proxy IP")
		}
	}
	if err := validateAuthEnvironment(cfg, frontendExplicit); err != nil {
		return WebConfig{}, err
	}

	return cfg, nil
}

// One deployment contract: the frontend and API share an origin, with a
// same-host HTTPS reverse proxy in deployed environments. No environment
// may silently exchange an OAuth code for a different frontend callback.
func validateAuthEnvironment(cfg WebConfig, frontendExplicit bool) error {
	googleConfigured := cfg.Google.ClientID != "" || cfg.Google.ClientSecret != "" || cfg.Google.RedirectURI != ""
	if googleConfigured && (cfg.Google.ClientID == "" || cfg.Google.ClientSecret == "" ||
		cfg.Google.RedirectURI != cfg.FrontendURL+"/auth/google/callback") {
		return errors.New("GOOGLE_REDIRECT_URI must equal FRONTEND_URL + /auth/google/callback; configure all Google settings together")
	}
	switch cfg.Environment {
	case "local":
		return nil
	case "dev", "production":
	default:
		return errors.New("invalid APP_ENV")
	}
	origin, err := url.Parse(cfg.FrontendURL)
	if err != nil || !frontendExplicit || origin.Scheme != "https" || origin.Hostname() == "" {
		return errors.New("dev and production require an explicit HTTPS FRONTEND_URL")
	}
	host := strings.ToLower(strings.TrimSuffix(origin.Hostname(), "."))
	ip := net.ParseIP(host)
	if host == "localhost" || strings.HasSuffix(host, ".localhost") || (ip != nil && (ip.IsLoopback() || ip.IsUnspecified())) {
		return errors.New("dev and production FRONTEND_URL must not be loopback")
	}
	listenHost, _, err := net.SplitHostPort(cfg.Addr)
	if err != nil || net.ParseIP(listenHost) == nil || !net.ParseIP(listenHost).IsLoopback() {
		return errors.New("dev and production HTTP_ADDR must be a loopback IP:port behind the same-host reverse proxy")
	}
	if (cfg.SMTP.TLSMode != "implicit" && cfg.SMTP.TLSMode != "starttls") || cfg.SMTP.Username == "" || cfg.SMTP.Password == "" {
		return errors.New("dev and production require authenticated TLS SMTP")
	}
	if !googleConfigured {
		return errors.New("dev and production require Google OAuth configuration for the supported sign-in journey")
	}
	return nil
}

// Keep operational errors visible, including recovery diagnostics.
func (e envValues) logLevelEnv() (log.Level, error) {
	value, ok := e.lookup("LOG_LEVEL")
	if !ok {
		return log.INFO, nil
	}
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "trace":
		return log.TRACE, nil
	case "debug":
		return log.DEBUG, nil
	case "info":
		return log.INFO, nil
	case "warn", "warning":
		return log.WARN, nil
	case "error":
		return log.ERROR, nil
	default:
		return log.UNDEFINED, errors.New("LOG_LEVEL must be trace, debug, info, warn, warning or error")
	}
}

func (e envValues) durationEnv(
	key string,
	fallback time.Duration,
) (time.Duration, error) {
	value, ok := e.lookup(key)
	if !ok {
		return fallback, nil
	}

	d, err := time.ParseDuration(value)
	if err != nil || d <= 0 {
		return 0, fmt.Errorf(
			"%s must be a positive duration (e.g. 5s)",
			key,
		)
	}

	return d, nil
}
