package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// MinJWTSecretLen is the shortest accepted HS256 signing secret.
const MinJWTSecretLen = 32

// weakJWTSecrets are placeholder values that have shipped in example configs and
// must never sign tokens on a real deployment.
var weakJWTSecrets = map[string]struct{}{
	"change-me-in-production": {},
	"changeme":                {},
	"secret":                  {},
	"development":             {},
	"test":                    {},
}

var ErrWeakJWTSecret = errors.New("insecure auth.jwt_secret")

// ErrInvalidTrustedProxy flags a server.trusted_proxies entry that is neither an IP nor a CIDR.
var ErrInvalidTrustedProxy = errors.New("invalid trusted proxy")

// envBoundKeys lists every config key overridable via a CHQ_-prefixed env var.
// MCPConfig gates the Model Context Protocol endpoint (spec 009). Off by default: it is
// an exposure-widening key, and the project's precedent for those is closed by default
// (auth.allow_registration). Nothing can depend on /mcp existing yet.
type MCPConfig struct {
	Enabled bool `mapstructure:"enabled"`
}

var envBoundKeys = []string{
	"server.port",
	"server.host",
	"database.driver",
	"database.dsn",
	"auth.jwt_secret",
	"auth.token_ttl",
	"auth.refresh_ttl",
	"auth.allow_registration",
	"google.client_id",
	"google.client_secret",
	"google.redirect_url",
	"oidc.issuer",
	"oidc.client_id",
	"oidc.client_secret",
	"oidc.redirect_url",
	"oidc.display_name",
	"oidc.scopes",
	"oidc.allow_provisioning",
	"oidc.allow_insecure_endpoint",
	"oidc.skip_tls_verify",
	"server.trusted_proxies",
	"server.max_body_bytes",
	"server.max_import_bytes",
	"server.read_timeout",
	"server.idle_timeout",
	"carddav.max_resource_bytes",
	"mcp.enabled",
	"backup.dir",
	"backup.schedule",
	"backup.max_restore_bytes",
	"merge.log_retention_days",
	"sync.runs_retention_days",
	"sync.allow_insecure_endpoints",
	"log.level",
	"log.format",
}

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	Auth     AuthConfig     `mapstructure:"auth"`
	Google   GoogleConfig   `mapstructure:"google"`
	OIDC     OIDCConfig     `mapstructure:"oidc"`
	CardDAV  CardDAVConfig  `mapstructure:"carddav"`
	MCP      MCPConfig      `mapstructure:"mcp"`
	Backup   BackupConfig   `mapstructure:"backup"`
	Merge    MergeConfig    `mapstructure:"merge"`
	Sync     SyncConfig     `mapstructure:"sync"`
	Log      LogConfig      `mapstructure:"log"`
}

type ServerConfig struct {
	Port int    `mapstructure:"port"`
	Host string `mapstructure:"host"`

	// TrustedProxies lists the reverse proxies whose X-Forwarded-For header may be
	// believed, as IPs or CIDR ranges. Empty (the default) means the app trusts no
	// forwarded header and treats the direct peer as the client — safe when exposed
	// directly, but it collapses per-client rate limiting behind a proxy.
	TrustedProxies []string `mapstructure:"trusted_proxies"`

	// MaxBodyBytes is the real ceiling: fasthttp reads a whole body into memory before any
	// handler runs, so with N concurrent uploads the worst case is N × this value. Set it to
	// what import actually needs rather than "with room to spare"; the per-route limits below
	// are policy on top of it, not protection.
	MaxBodyBytes int `mapstructure:"max_body_bytes"`

	// MaxImportBytes bounds an import upload. Must not exceed MaxBodyBytes, which would make
	// it a promise the server cannot keep.
	MaxImportBytes int `mapstructure:"max_import_bytes"`

	// ReadTimeout bounds how long a client may take to send its request. Without it a
	// connection dribbling one byte at a time holds a worker indefinitely.
	ReadTimeout time.Duration `mapstructure:"read_timeout"`

	// IdleTimeout bounds a kept-alive connection between requests.
	IdleTimeout time.Duration `mapstructure:"idle_timeout"`

	// WriteTimeout must stay 0. See the comment where it is applied in cmd/server/main.go:
	// restore and import run synchronously inside the HTTP request, so any write deadline
	// here truncates the response of an operation that is still mutating contacts.
	WriteTimeout time.Duration `mapstructure:"write_timeout"`
}

type DatabaseConfig struct {
	Driver string `mapstructure:"driver"`
	DSN    string `mapstructure:"dsn"`
}

type AuthConfig struct {
	JWTSecret  string        `mapstructure:"jwt_secret"`
	TokenTTL   time.Duration `mapstructure:"token_ttl"`
	RefreshTTL time.Duration `mapstructure:"refresh_ttl"`

	// AllowRegistration opens the public /auth/register endpoint to anyone who can reach the
	// port. It defaults to false: creating the first account is always permitted so a fresh
	// instance can be bootstrapped, but after that sign-up is an explicit choice.
	AllowRegistration bool `mapstructure:"allow_registration"`
}

type GoogleConfig struct {
	ClientID     string `mapstructure:"client_id"`
	ClientSecret string `mapstructure:"client_secret"`
	RedirectURL  string `mapstructure:"redirect_url"`
}

// OIDCConfig points the server at one OpenID Connect provider for sign-in (spec 011).
// All three of Issuer, ClientID and ClientSecret must be set together or the feature is
// off — a half-configured provider is refused at load, not served as routes that can
// never complete a flow.
type OIDCConfig struct {
	Issuer       string `mapstructure:"issuer"`
	ClientID     string `mapstructure:"client_id"`
	ClientSecret string `mapstructure:"client_secret"`
	RedirectURL  string `mapstructure:"redirect_url"`
	DisplayName  string `mapstructure:"display_name"`
	Scopes       string `mapstructure:"scopes"`

	// AllowProvisioning lets a first-time provider sign-in create a passwordless account.
	// It is deliberately independent of auth.allow_registration: the public register
	// endpoint and a provider-gated sign-in are different trust boundaries, and the
	// provider-side group allow-lists are who-may-sign-in policy that this app does not
	// duplicate. It never applies to an empty instance (the first account stays local) and
	// never assigns the admin role.
	AllowProvisioning bool `mapstructure:"allow_provisioning"`

	// AllowInsecureEndpoint permits a plain http issuer — the same deliberate leniency as
	// sync.allow_insecure_endpoints, for the LAN-IdP deployment.
	AllowInsecureEndpoint bool `mapstructure:"allow_insecure_endpoint"`

	// SkipTLSVerify accepts the provider's certificate without verification (self-signed
	// LAN deployments). The accepted risk mirrors the sync credential's identically named
	// option: an unverified channel is a channel where the client secret can be read.
	SkipTLSVerify bool `mapstructure:"skip_tls_verify"`
}

type CardDAVConfig struct {
	// MaxResourceBytes bounds one vCard. It is also announced to clients as
	// CARDDAV:max-resource-size so they learn the limit up front rather than by being
	// refused after uploading.
	MaxResourceBytes int `mapstructure:"max_resource_bytes"`
}

type BackupConfig struct {
	Dir      string `mapstructure:"dir"`
	Schedule string `mapstructure:"schedule"`

	// MaxRestoreBytes caps the decompressed size a restore will read. A gzip backup can
	// expand by orders of magnitude and restore holds the result in memory.
	MaxRestoreBytes int64 `mapstructure:"max_restore_bytes"`
}

// MergeConfig governs the record kept of contact merges.
type MergeConfig struct {
	// LogRetentionDays bounds how long merge_log rows live. Each row keeps a snapshot of the
	// discarded card, so without pruning the table grows by a contact per merge forever.
	LogRetentionDays int `mapstructure:"log_retention_days"`
}

// SyncConfig governs the record kept of pipeline runs.
type SyncConfig struct {
	// RunsRetentionDays bounds how long sync_runs rows live. The table gains a row per
	// pipeline execution, so unlike backup_runs it grows without bound.
	RunsRetentionDays int `mapstructure:"runs_retention_days"`

	// AllowInsecureEndpoints permits plain http provider URLs. Off by default: a sync request
	// carries the provider's username and password.
	AllowInsecureEndpoints bool `mapstructure:"allow_insecure_endpoints"`
}

type LogConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
}

// setDefaults registers every default in one place. Kept separate from Load so a test can
// assert that the set of known keys stays a subset of envBoundKeys: a key with a default but
// no BindEnv is invisible to AutomaticEnv, which is how CHQ_AUTH_JWT_SECRET was once ignored.
func setDefaults(v *viper.Viper) {
	v.SetDefault("server.port", 8080)
	v.SetDefault("server.host", "0.0.0.0")
	v.SetDefault("database.driver", "sqlite")
	v.SetDefault("database.dsn", "contactshq.db")
	// Short-lived by design. There is no token revocation list — a jti denylist would put a
	// database read on every authenticated request, and this deployment has one connection —
	// so the lifetime IS the revocation window. The SPA refreshes transparently, so a shorter
	// access token costs the user nothing.
	v.SetDefault("auth.token_ttl", "1h")
	v.SetDefault("auth.refresh_ttl", "168h")
	v.SetDefault("auth.allow_registration", false)
	v.SetDefault("oidc.display_name", "Single sign-on")
	v.SetDefault("oidc.scopes", "openid profile email")
	v.SetDefault("oidc.allow_provisioning", false)
	v.SetDefault("oidc.allow_insecure_endpoint", false)
	v.SetDefault("oidc.skip_tls_verify", false)
	v.SetDefault("server.max_body_bytes", 32<<20)
	v.SetDefault("server.max_import_bytes", 32<<20)
	v.SetDefault("server.read_timeout", "30s")
	v.SetDefault("server.idle_timeout", "120s")
	v.SetDefault("carddav.max_resource_bytes", 1<<20)
	v.SetDefault("mcp.enabled", false)
	v.SetDefault("backup.dir", "./backups")
	v.SetDefault("backup.schedule", "0 2 * * *")
	v.SetDefault("backup.max_restore_bytes", 128<<20)
	v.SetDefault("merge.log_retention_days", 30)
	v.SetDefault("sync.runs_retention_days", 90)
	v.SetDefault("sync.allow_insecure_endpoints", false)
	v.SetDefault("log.level", "info")
	v.SetDefault("log.format", "json")
}

// Load reads the configuration for serving traffic. It refuses anything the server must not
// start with — most importantly a missing or guessable auth.jwt_secret.
func Load() (*Config, error) {
	cfg, err := load()
	if err != nil {
		return nil, err
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

// LoadForCLI reads the same configuration for a subcommand that only touches the database.
//
// The full Validate is deliberately not relaxed for the server: refusing to start without a
// real signing secret is load-bearing. But a `set-password` run signs no tokens, and an
// operator recovering access to a deployment should not first have to reconstruct the secret
// the running server holds in its environment.
func LoadForCLI() (*Config, error) {
	cfg, err := load()
	if err != nil {
		return nil, err
	}
	if err := cfg.Database.validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func load() (*Config, error) {
	v := viper.New()

	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath("./configs")
	v.AddConfigPath(".")

	setDefaults(v)

	v.SetEnvPrefix("CHQ")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// AutomaticEnv only reaches Unmarshal for keys viper already knows about, so a key
	// with neither a default nor a config-file entry is invisible to it. Bind every key
	// explicitly — otherwise CHQ_AUTH_JWT_SECRET and the Google settings are silently
	// ignored on env-only deployments such as docker compose.
	for _, key := range envBoundKeys {
		if err := v.BindEnv(key); err != nil {
			return nil, fmt.Errorf("bind env for %s: %w", key, err)
		}
	}

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, err
		}
	}

	// carddav.path_prefix was removed: the CardDAV server is always mounted at /dav (the
	// constant is carddav.Prefix). The key is read here only to refuse it. A deployment that had
	// moved the mount would otherwise start, serve /dav, and leave every client asking for a path
	// that no longer answers — with nothing in the log to say why. The old default is harmless.
	if prefix := strings.TrimSpace(v.GetString("carddav.path_prefix")); prefix != "" && prefix != "/dav" {
		return nil, fmt.Errorf("%w: carddav.path_prefix — the CardDAV server is always mounted at "+
			"/dav. Remove the key; if this deployment had moved the mount, repoint its CardDAV "+
			"clients at /dav", ErrRemovedSetting)
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	// A list from an env var arrives as one comma-joined string; a YAML list arrives as
	// separate elements. Normalise both to a clean slice.
	cfg.Server.TrustedProxies = splitList(cfg.Server.TrustedProxies)

	return &cfg, nil
}

// splitList flattens comma-separated entries and drops blanks, so both a YAML list and a
// single "a,b,c" env value produce the same result.
func splitList(in []string) []string {
	out := make([]string, 0, len(in))
	for _, item := range in {
		for _, part := range strings.Split(item, ",") {
			if part = strings.TrimSpace(part); part != "" {
				out = append(out, part)
			}
		}
	}
	return out
}

// ErrInvalidDatabase flags a database section a command cannot work with.
var ErrInvalidDatabase = errors.New("invalid database configuration")

// Validate rejects configurations that are unsafe to serve traffic with.
//
// Auth comes first on purpose: a weak signing secret is the one misconfiguration that lets
// anyone forge admin tokens, so it is the message an operator should see.
func (c *Config) Validate() error {
	if err := c.Auth.validate(); err != nil {
		return err
	}
	if err := c.OIDC.validate(); err != nil {
		return err
	}
	if err := c.Server.validate(); err != nil {
		return err
	}
	if err := c.CardDAV.validate(); err != nil {
		return err
	}
	return c.Database.validate()
}

// ErrInvalidLimit flags a size limit that cannot be honoured.
var ErrInvalidLimit = errors.New("invalid size limit")

// ErrRemovedSetting flags a configuration key that no longer configures anything.
var ErrRemovedSetting = errors.New("removed setting")

func (d DatabaseConfig) validate() error {
	switch d.Driver {
	case "sqlite", "postgres":
	default:
		return fmt.Errorf("%w: database.driver must be sqlite or postgres, got %q",
			ErrInvalidDatabase, d.Driver)
	}
	if strings.TrimSpace(d.DSN) == "" {
		return fmt.Errorf("%w: database.dsn is not set", ErrInvalidDatabase)
	}
	return nil
}

func (s ServerConfig) validate() error {
	// Fail fast on a typo rather than silently trusting nothing, which would leave the
	// operator believing rate limiting keys on the real client.
	for _, p := range s.TrustedProxies {
		if net.ParseIP(p) != nil {
			continue
		}
		if _, _, err := net.ParseCIDR(p); err == nil {
			continue
		}
		return fmt.Errorf("%w: %q is not an IP address or CIDR range", ErrInvalidTrustedProxy, p)
	}

	if s.MaxBodyBytes <= 0 {
		return fmt.Errorf("%w: server.max_body_bytes must be positive", ErrInvalidLimit)
	}
	if s.MaxImportBytes <= 0 {
		return fmt.Errorf("%w: server.max_import_bytes must be positive", ErrInvalidLimit)
	}
	// A per-route limit above the global one is a promise the server cannot keep: fasthttp
	// rejects the request before the route's middleware ever sees it.
	if s.MaxImportBytes > s.MaxBodyBytes {
		return fmt.Errorf("%w: server.max_import_bytes (%d) exceeds server.max_body_bytes (%d)",
			ErrInvalidLimit, s.MaxImportBytes, s.MaxBodyBytes)
	}
	// Fail fast rather than silently truncating long uploads; see cmd/server/main.go.
	if s.WriteTimeout != 0 {
		return fmt.Errorf("%w: server.write_timeout must be 0 — restore and import run "+
			"synchronously inside the request and a write deadline truncates them", ErrInvalidLimit)
	}
	return nil
}

func (c CardDAVConfig) validate() error {
	if c.MaxResourceBytes <= 0 {
		return fmt.Errorf("%w: carddav.max_resource_bytes must be positive", ErrInvalidLimit)
	}
	return nil
}

func (a AuthConfig) validate() error {
	secret := strings.TrimSpace(a.JWTSecret)

	if secret == "" {
		return fmt.Errorf("%w: auth.jwt_secret is not set — generate one with `openssl rand -hex 32` "+
			"and pass it via CHQ_AUTH_JWT_SECRET or configs/config.yaml", ErrWeakJWTSecret)
	}

	if _, weak := weakJWTSecrets[strings.ToLower(secret)]; weak {
		return fmt.Errorf("%w: auth.jwt_secret is a well-known placeholder value — anyone can forge "+
			"admin tokens against this server. Generate one with `openssl rand -hex 32`", ErrWeakJWTSecret)
	}

	if len(secret) < MinJWTSecretLen {
		return fmt.Errorf("%w: auth.jwt_secret must be at least %d characters (got %d) — "+
			"generate one with `openssl rand -hex 32`", ErrWeakJWTSecret, MinJWTSecretLen, len(secret))
	}

	return nil
}

// ErrInvalidOIDC flags an oidc section that cannot serve sign-in.
var ErrInvalidOIDC = errors.New("invalid oidc configuration")

// Armed reports whether OIDC sign-in is on: the feature is exactly the three values set
// together. Everything downstream — service construction, route registration, the public
// config block — keys off this, the same nil-gate the Google sync service uses.
func (o OIDCConfig) Armed() bool {
	return o.Issuer != "" && o.ClientID != "" && o.ClientSecret != ""
}

// validate enforces the all-three-or-none rule and the URL shapes. A half-configured
// provider would otherwise register routes that can never complete a flow — the operator
// sees the broken sign-in button, not the missing key.
func (o OIDCConfig) validate() error {
	issuer := strings.TrimSpace(o.Issuer)

	if issuer == "" {
		if o.ClientID != "" || o.ClientSecret != "" {
			return fmt.Errorf("%w: oidc.client_id/oidc.client_secret are set but oidc.issuer is not — "+
				"all three are required together, or none", ErrInvalidOIDC)
		}
		return nil
	}

	if o.ClientID == "" {
		return fmt.Errorf("%w: oidc.issuer is set but oidc.client_id is not — all three are required together", ErrInvalidOIDC)
	}
	if o.ClientSecret == "" {
		return fmt.Errorf("%w: oidc.issuer is set but oidc.client_secret is not — all three are required together", ErrInvalidOIDC)
	}

	u, err := url.Parse(issuer)
	if err != nil {
		return fmt.Errorf("%w: oidc.issuer is not a valid URL: %v", ErrInvalidOIDC, err)
	}
	if u.Host == "" {
		return fmt.Errorf("%w: oidc.issuer must have a host", ErrInvalidOIDC)
	}
	if u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return fmt.Errorf("%w: oidc.issuer must be a bare URL — no userinfo, query or fragment", ErrInvalidOIDC)
	}
	if u.Scheme != "https" && !o.AllowInsecureEndpoint {
		return fmt.Errorf("%w: oidc.issuer scheme must be https (got %q) — set oidc.allow_insecure_endpoint "+
			"deliberately for a plain-http LAN provider", ErrInvalidOIDC, u.Scheme)
	}

	if o.RedirectURL != "" {
		u, err := url.Parse(o.RedirectURL)
		if err != nil {
			return fmt.Errorf("%w: oidc.redirect_url is not a valid URL: %v", ErrInvalidOIDC, err)
		}
		if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return fmt.Errorf("%w: oidc.redirect_url must be an absolute http or https URL", ErrInvalidOIDC)
		}
		if u.User != nil || u.Fragment != "" {
			return fmt.Errorf("%w: oidc.redirect_url must have no userinfo or fragment", ErrInvalidOIDC)
		}
	}

	// A scope list without openid cannot produce an ID token, so the flow would run and
	// then fail at verification with a message that names nothing the operator controls.
	// openid is additionally always requested regardless; this check is the loud one.
	scopes := strings.Fields(o.Scopes)
	hasOpenID := false
	for _, s := range scopes {
		if s == "openid" {
			hasOpenID = true
			break
		}
	}
	if !hasOpenID {
		return fmt.Errorf("%w: oidc.scopes must include openid — without it no ID token is issued and "+
			"sign-in cannot complete", ErrInvalidOIDC)
	}

	return nil
}
