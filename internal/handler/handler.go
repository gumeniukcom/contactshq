package handler

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gumeniukcom/contactshq/internal/handler/middleware"
	"github.com/gumeniukcom/contactshq/internal/repository"
	"github.com/gumeniukcom/contactshq/internal/service"
	chqsync "github.com/gumeniukcom/contactshq/internal/sync"
	"github.com/gumeniukcom/contactshq/internal/worker"
	"github.com/uptrace/bun"
	"go.uber.org/zap"
)

// dbPingTimeout keeps a stalled database from turning the health endpoint into
// another thing that hangs.
const dbPingTimeout = 2 * time.Second

type Services struct {
	Version           string
	BuildTime         string
	Auth              *service.AuthService
	User              *service.UserService
	Contact           *service.ContactService
	Importer          *service.ImporterService
	Exporter          *service.ExporterService
	QRCode            *service.QRCodeService
	Pipeline          *service.PipelineService
	Backup            *service.BackupService
	Orchestrator      *chqsync.PipelineOrchestrator
	Worker            worker.TaskWorker
	SyncRunRepo       repository.SyncRunRepository
	SyncStateRepo     repository.SyncStateRepository
	SyncConflictRepo  repository.SyncConflictRepository
	ProviderConnRepo  repository.ProviderConnectionRepository
	DupRepo           repository.PotentialDuplicateRepository
	MergeLogRepo      repository.MergeLogRepository
	BackupRunRepo     repository.BackupRunRepository
	DupDetector       *service.DuplicateDetector
	MergeService      *service.MergeService
	DedupSettingsRepo repository.UserDedupSettingsRepository
	Scheduler         *worker.Scheduler
	GoogleOAuth       *service.GoogleOAuthService
	OIDC              *service.OIDCService
	AppPassword       *service.AppPasswordService
	SyncConflict      *service.SyncConflictService

	// Limits carries the per-route body caps. A zero Default disables the middleware, which
	// is what tests that do not care about limits get.
	Limits middleware.BodyLimits

	// EndpointPolicy decides which provider URLs this deployment is willing to fetch.
	EndpointPolicy chqsync.EndpointPolicy

	// DB backs the health check's connectivity probe.
	DB *bun.DB

	// Logger lets handlers record the cause behind a generic 5xx. Optional; nil becomes a
	// no-op logger so tests need not supply one.
	Logger *zap.Logger
}

func Register(app *fiber.App, svc Services) {
	authHandler := NewAuthHandler(svc.Auth).WithOIDC(svc.OIDC)
	userHandler := NewUserHandler(svc.User)
	contactHandler := NewContactHandler(svc.Contact)
	adminHandler := NewAdminHandler(svc.User)
	syncHandler := NewSyncHandler(svc.SyncRunRepo, svc.SyncStateRepo, svc.SyncConflictRepo, svc.ProviderConnRepo, svc.SyncConflict, svc.Worker).
		WithEndpointPolicy(svc.EndpointPolicy)
	credHandler := NewCredentialHandler(svc.ProviderConnRepo, svc.EndpointPolicy)

	api := app.Group("/api/v1")

	// One middleware for the whole API, resolving the limit per path. Mounting a narrow limit
	// here and a wider one on /import would not work: both would run, this one first, and its
	// 413 would win.
	if svc.Limits.Default > 0 {
		api.Use(middleware.BodyLimit(svc.Limits))
	}

	// Auth (public, rate-limited). Register and login share one bucket: both verify or
	// derive an argon2id hash, so they gate the same expensive work.
	auth := api.Group("/auth")
	credentialLimit := middleware.RateLimiter(middleware.CredentialRateLimit)
	auth.Post("/register", credentialLimit, authHandler.Register)
	auth.Post("/login", credentialLimit, authHandler.Login)
	auth.Post("/refresh", middleware.RateLimiter(middleware.RefreshRateLimit), authHandler.Refresh)
	// Registered before the JWT barrier below: the login screen has no token yet and needs
	// to know whether to render a sign-up form.
	auth.Get("/config", authHandler.Config)

	// Google OAuth2 callback (public — browser redirect from Google)
	if svc.GoogleOAuth != nil {
		googleHandler := NewGoogleHandler(svc.GoogleOAuth, svc.ProviderConnRepo)
		auth.Get("/google/callback", googleHandler.Callback)
	}

	// OIDC sign-in (spec 011). The three public routes sit before the JWT barrier with
	// the other credential routes: /start and /token are the SPA's unauthenticated entry
	// points, and /callback is where the provider's browser redirect lands. Each gets its
	// own rate-limit bucket — an OIDC spray must not lock the password-login bucket.
	if svc.OIDC != nil {
		oidcHandler := NewOIDCHandler(svc.OIDC, svc.Auth, svc.Logger)
		oidcStartLimit := middleware.RateLimiter(middleware.OIDCStartRateLimit)
		auth.Post("/oidc/start", oidcStartLimit, oidcHandler.Start)
		auth.Get("/oidc/callback", middleware.RateLimiter(middleware.OIDCCallbackRateLimit), oidcHandler.Callback)
		auth.Post("/oidc/token", middleware.RateLimiter(middleware.OIDCExchangeRateLimit), oidcHandler.Exchange)
	}

	// Protected routes
	protected := api.Use(middleware.JWTAuth(svc.Auth))

	// One limiter instance shared by every expensive route below: RateLimiter's counter
	// belongs to the handler it returns, so passing this same value to several routes is
	// what makes them share a budget rather than each getting their own.
	expensive := middleware.RateLimiter(middleware.ExpensiveOpRateLimit)

	// User
	users := protected.Group("/users")
	users.Get("/me", userHandler.GetMe)
	users.Put("/me", userHandler.UpdateMe)
	users.Put("/me/password", userHandler.ChangePassword)
	users.Delete("/me", userHandler.DeleteMe)

	// Contacts — static sub-paths must come before /:id
	contacts := protected.Group("/contacts")
	contacts.Get("/", contactHandler.List)
	contacts.Get("/facets", contactHandler.Facets)
	contacts.Post("/", contactHandler.Create)
	contacts.Post("/bulk-delete", contactHandler.BulkDelete)
	contacts.Delete("/", contactHandler.DeleteAll)

	// Duplicate detection & merge (before /:id to avoid shadowing)
	if svc.DupDetector != nil && svc.MergeService != nil && svc.DupRepo != nil {
		dupHandler := NewDuplicateHandler(svc.DupDetector, svc.MergeService, svc.DupRepo, svc.DedupSettingsRepo, svc.Scheduler).
			WithMergeLog(svc.MergeLogRepo)
		contacts.Get("/duplicates", dupHandler.List)
		contacts.Get("/duplicates/count", dupHandler.Count)
		contacts.Get("/duplicates/settings", dupHandler.GetSettings)
		contacts.Put("/duplicates/settings", dupHandler.SaveSettings)
		// Registered after the static paths above and before contacts.Get("/:id") below:
		// Fiber matches in registration order, so "/duplicates/count" would otherwise be
		// swallowed by "/duplicates/:id".
		contacts.Get("/duplicates/:id", dupHandler.Get)
		contacts.Post("/duplicates/detect", expensive, dupHandler.Detect)
		contacts.Post("/duplicates/:id/dismiss", dupHandler.Dismiss)
		contacts.Post("/merge", dupHandler.Merge)
		contacts.Get("/merge-log", dupHandler.MergeLog)
	}

	contacts.Get("/:id", contactHandler.Get)
	contacts.Put("/:id", contactHandler.Update)
	contacts.Delete("/:id", contactHandler.Delete)
	contacts.Get("/:id/vcard", contactHandler.GetVCard)

	// Import/Export
	if svc.Importer != nil {
		importHandler := NewImportHandler(svc.Importer)
		// The larger allowance for these routes is declared in Services.Limits.Overrides,
		// not mounted here — see the note where the middleware is registered.
		imp := protected.Group("/import")
		imp.Post("/vcard", expensive, importHandler.ImportVCard)
		imp.Post("/csv", expensive, importHandler.ImportCSV)
	}

	if svc.Exporter != nil {
		exportHandler := NewExportHandler(svc.Exporter)
		exp := protected.Group("/export")
		exp.Get("/vcard", exportHandler.ExportVCard)
		exp.Get("/csv", exportHandler.ExportCSV)
		exp.Get("/json", exportHandler.ExportJSON)
	}

	if svc.QRCode != nil {
		qrHandler := NewQRCodeHandler(svc.QRCode, svc.Contact)
		contacts.Get("/:id/qrcode", qrHandler.GenerateQR)
	}

	// Credentials (connection vault)
	creds := protected.Group("/credentials")
	creds.Get("/", credHandler.List)
	creds.Post("/", credHandler.Create)
	creds.Get("/:id", credHandler.Get)
	creds.Put("/:id", credHandler.Update)
	creds.Delete("/:id", credHandler.Delete)

	// Setup / profiles
	profileHandler := NewProfileHandler()
	setup := protected.Group("/setup")
	setup.Get("/ios-profile", profileHandler.IOSProfile)

	// App passwords
	if svc.AppPassword != nil {
		appPwHandler := NewAppPasswordHandler(svc.AppPassword)
		appPw := protected.Group("/app-passwords")
		appPw.Post("/", appPwHandler.Create)
		appPw.Get("/", appPwHandler.List)
		appPw.Delete("/:id", appPwHandler.Delete)
	}

	// Google OAuth2 (protected)
	if svc.GoogleOAuth != nil {
		googleHandler := NewGoogleHandler(svc.GoogleOAuth, svc.ProviderConnRepo)
		googleGroup := protected.Group("/auth/google")
		googleGroup.Post("/init", googleHandler.InitAuth)
		googleGroup.Get("/status", googleHandler.Status)
		googleGroup.Delete("/disconnect", googleHandler.Disconnect)
	}

	// OIDC linking and identity management (protected, spec 011)
	if svc.OIDC != nil {
		oidcHandler := NewOIDCHandler(svc.OIDC, svc.Auth, svc.Logger)
		oidcLinkLimit := middleware.RateLimiter(middleware.OIDCStartRateLimit)
		oidcGroup := protected.Group("/auth/oidc")
		oidcGroup.Post("/link", oidcLinkLimit, oidcHandler.Link)
		oidcGroup.Get("/identities", oidcHandler.Identities)
		oidcGroup.Delete("/identities/:id", oidcHandler.Unlink)
	}

	// Sync
	syncGroup := protected.Group("/sync")
	syncGroup.Get("/providers", syncHandler.ListProviders)
	syncGroup.Post("/carddav/connect", syncHandler.CardDAVConnect)
	syncGroup.Post("/carddav/trigger", syncHandler.CardDAVTrigger)
	syncGroup.Delete("/providers/:id", syncHandler.DisconnectProvider)
	syncGroup.Get("/status", syncHandler.Status)
	syncGroup.Get("/history", syncHandler.History)
	syncGroup.Get("/conflicts", syncHandler.ListConflicts)
	syncGroup.Get("/conflicts/count", syncHandler.CountConflicts)
	syncGroup.Get("/conflicts/:id", syncHandler.GetConflict)
	syncGroup.Post("/conflicts/:id/resolve", syncHandler.ResolveConflict)
	syncGroup.Post("/conflicts/:id/dismiss", syncHandler.DismissConflict)

	// Pipelines
	if svc.Pipeline != nil && svc.Orchestrator != nil {
		pipelineHandler := NewPipelineHandler(svc.Pipeline, svc.Orchestrator, svc.SyncRunRepo, svc.Scheduler).
			WithEndpointPolicy(svc.EndpointPolicy)
		pipelines := protected.Group("/pipelines")
		pipelines.Get("/", pipelineHandler.List)
		pipelines.Post("/", pipelineHandler.Create)
		pipelines.Get("/:id", pipelineHandler.Get)
		pipelines.Put("/:id", pipelineHandler.Update)
		pipelines.Delete("/:id", pipelineHandler.Delete)
		pipelines.Post("/:id/trigger", expensive, pipelineHandler.Trigger)
		pipelines.Get("/:id/runs", pipelineHandler.ListRuns)
	}

	// Backup
	if svc.Backup != nil {
		backupHandler := NewBackupHandler(svc.Backup, svc.Scheduler, svc.Logger).
			WithRunRepo(svc.BackupRunRepo)
		backup := protected.Group("/backup")
		backup.Post("/create", expensive, backupHandler.Create)
		backup.Get("/list", backupHandler.List)
		backup.Get("/runs", backupHandler.Runs)
		backup.Get("/status", backupHandler.Status)
		backup.Get("/settings", backupHandler.GetSettings)
		backup.Put("/settings", backupHandler.SaveSettings)
		backup.Get("/download/:id", backupHandler.Download)
		backup.Delete("/:id", backupHandler.Delete)
		backup.Post("/restore/:id", expensive, backupHandler.Restore)
	}

	// Admin
	admin := protected.Group("/admin", middleware.AdminOnly())
	admin.Get("/users", adminHandler.ListUsers)
	// Not authHandler.Register: an administrator adding a user must not be blocked by the
	// public sign-up policy.
	admin.Post("/users", authHandler.AdminCreateUser)
	admin.Put("/users/:id/role", adminHandler.UpdateUserRole)
	admin.Delete("/users/:id", adminHandler.DeleteUser)

	// Health check
	// A health check that only proves the process is running is worse than none: it told
	// container orchestrators everything was fine while every request 500'd against a
	// database the server could not reach.
	app.Get("/health", func(c *fiber.Ctx) error {
		body := fiber.Map{
			"status":     "ok",
			"version":    svc.Version,
			"build_time": svc.BuildTime,
		}

		// Queue state was previously unobservable from outside the process: a backlog looked
		// identical to an idle system. Reported, never fatal: answering 503 here would make
		// the container health check restart the process, and a restart is precisely what
		// loses the queued jobs.
		if svc.Worker != nil {
			body["queue_depth"] = svc.Worker.QueueDepth()
		}

		if svc.DB != nil {
			ctx, cancel := context.WithTimeout(c.Context(), dbPingTimeout)
			defer cancel()

			if err := svc.DB.PingContext(ctx); err != nil {
				body["status"] = "degraded"
				body["database"] = "unreachable"
				return c.Status(fiber.StatusServiceUnavailable).JSON(body)
			}
			body["database"] = "ok"

			// The first thing an operator wants to know after an upgrade: which schema is
			// actually applied.
			if version, err := repository.SchemaVersion(ctx, svc.DB); err == nil {
				body["schema_version"] = version
			}
		}

		return c.JSON(body)
	})
}
