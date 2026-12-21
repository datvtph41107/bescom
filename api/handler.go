package api

import (
	"context"
	"net"
	"net/http"
	"time"

	db "github.com/datvtph41107/bescom/db/sqlc"
	"github.com/datvtph41107/bescom/modules/log"
	"github.com/datvtph41107/bescom/modules/setting"
	"github.com/datvtph41107/bescom/modules/web/routing"
)

// Config contains only the settings used by HTTP handlers.
type Config struct {
	Environment           string
	TrustedProxyIP        net.IP
	FrontendURL           string
	DBQueryTimeout        time.Duration
	PasswordBlocklistFile string
	AuthKey               []byte
	SMTP                  SMTPConfig
	Google                GoogleConfig
}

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

// StartHTTPLoggers configures the loggers used by ingress.
// StartDefault owns the manager and drains all named loggers at shutdown.
func StartHTTPLoggers(cfg setting.LogConfig) HTTPLoggers {
	// Keep rejections visible at LOG_LEVEL=error, independent of router/access.
	// A burst of rejected requests must not consume the application error queue.
	security := log.GetLogger("security")
	security.ReplaceAllWriters(log.NewEventWriterConsole("security", log.WriterMode{
		Level:        log.WARN,
		Flags:        log.FlagsFromBits(log.Ldate | log.Ltime | log.LUTC | log.Llevelinitial),
		WriterOption: log.WriterConsoleOption{Stderr: true},
	}))
	logs := HTTPLoggers{security: security}
	if cfg.Router.Writer != nil {
		logs.requests = &routing.LoggerRequestManager{}
		router := log.GetLogger("router")
		router.ReplaceAllWriters(cfg.Router.Writer)
		logs.router = routing.LogPrinter(router)
	}
	if cfg.Access != nil {
		logs.access = log.GetLogger("access")
		logs.access.ReplaceAllWriters(cfg.Access)
	}
	return logs
}

// StartSlowDetector returns the shutdown hook owned by the HTTP server.
func (logs HTTPLoggers) StartSlowDetector(ctx context.Context, threshold time.Duration) func() {
	if logs.requests == nil {
		return func() {}
	}
	return logs.requests.StartSlowQueryDetector(ctx, threshold, logs.logSlowRequest)
}

// NewHandler builds the live router. The caller owns the pool and schema check.
func NewHandler(store db.Store, cfg Config, logs HTTPLoggers, check func(context.Context) error) (http.Handler, error) {
	auth, err := newAuth(store, cfg)
	if err != nil {
		return nil, err
	}
	return ingress(cfg, logs, newRouter(auth, readyHandler(check, cfg.DBQueryTimeout))), nil
}
