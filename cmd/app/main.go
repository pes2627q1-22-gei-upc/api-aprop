package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"math"
	"net/http"
	"os"
	"strconv"
	"time"
	_ "time/tzdata" // the runtime image has no time zone database

	"github.com/joho/godotenv"

	"api-aprop/internal/clients/firebase_client"
	"api-aprop/internal/clients/gencat_client"
	"api-aprop/internal/clients/google_calendar_client"
	"api-aprop/internal/clients/groq_client"
	"api-aprop/internal/clients/s3_client"
	"api-aprop/internal/clients/talaia_client"
	"api-aprop/internal/clients/translate_client"
	"api-aprop/internal/drivers/postgres_driver"
	"api-aprop/internal/handlers/admin_handler"
	"api-aprop/internal/handlers/agenda_handler"
	"api-aprop/internal/handlers/assistant_handler"
	"api-aprop/internal/handlers/auth_handler"
	"api-aprop/internal/handlers/congestion_handler"
	"api-aprop/internal/handlers/event_handler"
	"api-aprop/internal/handlers/message_handler"
	"api-aprop/internal/handlers/notification_handler"
	"api-aprop/internal/handlers/password_reset_handler"
	"api-aprop/internal/handlers/preference_handler"
	"api-aprop/internal/handlers/push_handler"
	"api-aprop/internal/handlers/rating_handler"
	"api-aprop/internal/handlers/report_handler"
	"api-aprop/internal/handlers/signup_handler"
	"api-aprop/internal/handlers/user_handler"
	"api-aprop/internal/middleware/admin_middleware"
	"api-aprop/internal/middleware/apikey_middleware"
	"api-aprop/internal/middleware/auth_middleware"
	"api-aprop/internal/middleware/cors_middleware"
	"api-aprop/internal/middleware/rate_limit_middleware"
	"api-aprop/internal/middleware/security_headers_middleware"
	postgres_repository "api-aprop/internal/repositories/postgres"
	"api-aprop/internal/router"
	"api-aprop/internal/services/admin_service"
	"api-aprop/internal/services/assistant_service"
	"api-aprop/internal/services/auth_service"
	"api-aprop/internal/services/calendar_export_service"
	"api-aprop/internal/services/congestion_service"
	"api-aprop/internal/services/event_service"
	"api-aprop/internal/services/message_service"
	"api-aprop/internal/services/moderation_service"
	"api-aprop/internal/services/notification_service"
	"api-aprop/internal/services/password_reset_service"
	"api-aprop/internal/services/preference_service"
	"api-aprop/internal/services/push_service"
	"api-aprop/internal/services/rating_service"
	"api-aprop/internal/services/report_service"
	"api-aprop/internal/services/signup_service"
	"api-aprop/internal/services/text_moderation_service"
	"api-aprop/internal/services/translation_service"
	"api-aprop/internal/services/user_service"
	"api-aprop/internal/services/xp_service"
	"api-aprop/migrations"
	"api-aprop/supabase"
)

const (
	appName = "api-aprop"

	// Relative dates in the chatbot queries ("demà", "aquest cap de setmana") are resolved in this time zone
	timeZone = "Europe/Madrid"

	// Database environment variables
	dbEnvHost      = "DB_HOST"
	dbEnvPort      = "DB_PORT"
	dbEnvUsername  = "DB_USERNAME"
	dbEnvPassword  = "DB_PASSWORD"
	dbEnvDatabase  = "DB_DATABASE"
	dbEnvSslMode   = "DB_SSLMODE"   // optional, defaults to defaultSslMode
	dbEnvPoolSize  = "DB_POOL_SIZE" // optional, defaults to the pgxpool default
	defaultSslMode = "disable"

	// CORS environment variable: comma separated origins (frontend domains) that can call the API from a browser.
	// Optional: without it no browser origin is allowed. The wildcard * is ignored.
	corsEnvAllowedOrigins = "CORS_ALLOWED_ORIGINS"
	// Origins of the admin webapp (US #332), added to the allowed ones
	corsEnvAdminOrigins = "CORS_ADMIN_ORIGINS" // optional

	// Mobilicat environment variables
	mobilicatEnvAPIKey      = "MOBILICAT_API_KEY"      // optional: without it the congestion endpoint answers 503
	mobilicatEnvCongestionK = "MOBILICAT_CONGESTION_K" // optional, defaults to congestion_service.DefaultK

	// Translator service (event translations, US #28)
	translatorEnvURL    = "TRANSLATOR_URL"     // optional: without it events are not translated
	translatorEnvAPIKey = "TRANSLATOR_API_KEY" // optional: only if the server requires a key

	// Firebase Web API key (Firebase console > Project settings > General): Firebase Auth REST API
	firebaseEnvWebAPIKey = "FIREBASE_WEB_API_KEY" // optional: without it the password reset endpoint answers 503

	// Push notifications (Taiga #275): how often the outbox of Notifications is pushed through FCM
	pushEnvDispatchInterval     = "PUSH_DISPATCH_INTERVAL" // optional, a Go duration, defaults to defaultPushDispatchInterval
	defaultPushDispatchInterval = 30 * time.Second

	// Automatic check of the text of the unofficial events (US #306): "ai" (default, lexicon + language model),
	// "lexical" or "off"
	textModerationEnv = "TEXT_MODERATION" // optional

	// Rate limit of the requests (issue #290): "on" (default) or "off"
	rateLimitEnv = "RATE_LIMIT" // optional
	// "true" when the API is only reachable through one reverse proxy that sets X-Forwarded-For
	rateLimitEnvTrustProxy = "RATE_LIMIT_TRUST_PROXY" // optional, defaults to false
)

func runDaily(task func()) {
	go func() {
		for {
			now := time.Now()

			next := time.Date(
				now.Year(), now.Month(), now.Day(),
				0, 0, 0, 0,
				now.Location(),
			)

			// If today's time has passed, schedule tomorrow.
			if !next.After(now) {
				next = next.AddDate(0, 0, 1)
			}

			log.Printf("next load: %s", next.String())
			timer := time.NewTimer(time.Until(next))
			<-timer.C
			log.Printf("loading official events")
			task()
		}
	}()
}

func checkForReminders(minute_interval int, handle_notifs func()) {
	go func() {
		handle_notifs()
		for {
			now := time.Now()
			next := now.Add(time.Minute * time.Duration(minute_interval))
			log.Printf("next reminder load: %s", next.String())
			timer := time.NewTimer(time.Until(next))
			<-timer.C
			log.Printf("loading reminders")
			handle_notifs()
		}
	}()
}

// runEvery runs task now and then every interval, in the background.
func runEvery(interval time.Duration, task func()) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			task()
			<-ticker.C
		}
	}()
}

func main() {
	// Configuration
	if err := godotenv.Load(".env", ".env.example"); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatalf("load .env: %v", err)
	}

	port := getEnv("PORT")
	appToken := getEnv("APP_TOKEN")
	// Path to the Firebase service account JSON (Firebase console > Project settings > Service accounts)
	firebaseCredentialsFile := getEnv("FIREBASE_CREDENTIALS_FILE")
	gencatEventsURL := getEnv("GENCAT_EVENTS_URL")
	gencatPageSize, err := strconv.Atoi(getEnv("GENCAT_PAGE_SIZE"))
	talaiaEventsURL := getEnv("TALAIA_EVENTS_URL")
	talaiaAPIKey := getEnv("TALAIA_API_KEY")
	if err != nil {
		log.Fatalf("invalid GENCAT_PAGE_SIZE: %v", err)
	}
	groqAPIKey := getEnv("GROQ_API_KEYS")
	groqModel := getEnv("GROQ_MODEL")
	location, err := time.LoadLocation(timeZone)
	if err != nil {
		log.Fatalf("load time zone %s: %v", timeZone, err)
	}

	// Database
	dbHost := getEnv(dbEnvHost)
	dbPort := getEnv(dbEnvPort)
	dbUsername := getEnv(dbEnvUsername)
	dbPassword := getEnv(dbEnvPassword)
	dbDatabase := getEnv(dbEnvDatabase)
	dbSslMode := os.Getenv(dbEnvSslMode)
	if dbSslMode == "" {
		dbSslMode = defaultSslMode
	}

	dbOptions := map[string]string{
		"application_name": appName,
		"sslmode":          dbSslMode,
	}
	dbPoolSize := os.Getenv(dbEnvPoolSize)
	if dbPoolSize != "" {
		poolSize, err := strconv.Atoi(dbPoolSize)
		if err != nil || poolSize <= 0 {
			slog.Error(fmt.Sprintf("Please set the %s environment variable to a positive integer", dbEnvPoolSize))
			os.Exit(1)
		}
		dbOptions["pool_max_conns"] = dbPoolSize
	}

	dbConfig := postgres_driver.NewConfig(
		dbHost, dbPort, dbUsername, dbPassword, dbDatabase,
		dbOptions,
	)

	postgresDriver := postgres_driver.New()
	if err := postgresDriver.Connect(dbConfig.GetConnectionString(), context.Background()); err != nil {
		slog.Error("Error connecting to database", "error", err)
		os.Exit(1)
	}
	slog.Info("Successfully connected to database")
	defer postgresDriver.Close()

	// Migrate database
	if err := postgresDriver.MigrateFSWithSupabase(migrations.EmbedFS, supabase.MigrationsFS); err != nil {
		slog.Error("Error migrating database", "error", err)
		os.Exit(1)
	}
	slog.Info("Database schema is up to date.")

	// `api migrate` only migrates and exits: used by CI and, once Render's plan allows it,
	// as preDeployCommand so a failed migration never replaces the running version.
	if len(os.Args) > 1 && os.Args[1] == "migrate" {
		return
	}

	// Clients
	httpClient := &http.Client{Timeout: 15 * time.Second}
	gencatClient := gencat_client.NewGencatClient(httpClient, gencatEventsURL, appToken)
	var chatClient groq_client.Client = groq_client.NewGroqClient(httpClient, groq_client.DefaultBaseURL, groqAPIKey, groqModel)
	// Gemini is the backup when every Groq key fails.
	if geminiKey := os.Getenv("GEMINI_API_KEY"); geminiKey != "" {
		geminiModel := os.Getenv("GEMINI_MODEL")
		if geminiModel == "" {
			geminiModel = "gemini-3.8-flash" // TODO(DP-027): gemini-2.5-flash returns 404; this one is the model Google suggests, not verified with a successful call
		}
		chatClient = groq_client.NewFallbackClient(chatClient, groq_client.NewGroqClient(httpClient, groq_client.GeminiBaseURL, geminiKey, geminiModel))
	}
	// Supabase Storage: profile pictures in a private bucket served with signed URLs (#247) and event posters in a
	// public bucket (#360)
	s3Client := s3_client.NewS3Client(httpClient, s3_client.S3Config{
		SupabaseURL:      os.Getenv("SUPABASE_URL"),
		SecretKey:        os.Getenv("SUPABASE_SECRET_KEY"),
		AvatarBucket:     os.Getenv("S3_AVATAR_BUCKET"),
		EventImageBucket: os.Getenv("S3_EVENT_IMAGE_BUCKET"),
	})
	if os.Getenv("SUPABASE_URL") == "" || os.Getenv("SUPABASE_SECRET_KEY") == "" {
		slog.Warn("SUPABASE_URL or SUPABASE_SECRET_KEY not set; avatar and event image uploads answer 503 and stored avatars are hidden")
	}
	talaiaClient := talaia_client.NewTalaiaClient(httpClient, talaiaEventsURL, talaiaAPIKey)
	calendarClient := google_calendar_client.New(httpClient, "")

	// CORS: it wraps the auth middleware (see router.NewRouter) because browsers send the preflight without the token.
	// Requests without an Origin header (mobile app, curl) are not affected.
	// TODO(DP-063): the production frontend domains are set on the deploy (Render), not here.
	corsOrigins, corsWildcardIgnored := cors_middleware.ParseOrigins(os.Getenv(corsEnvAllowedOrigins), os.Getenv(corsEnvAdminOrigins))
	if corsWildcardIgnored {
		slog.Warn("CORS wildcard * ignored: list the frontend origins in " + corsEnvAllowedOrigins + " or " + corsEnvAdminOrigins)
	}
	if len(corsOrigins) == 0 {
		slog.Warn("no CORS origins set (" + corsEnvAllowedOrigins + ", " + corsEnvAdminOrigins + "): browsers cannot call the API")
	} else {
		slog.Info("CORS origins allowed", "origins", corsOrigins)
	}
	corsMiddleware := cors_middleware.New(corsOrigins)
	ipRateLimit, userRateLimit, passwordResetRateLimit := rateLimits()

	var authMiddleware func(http.Handler) http.Handler
	var accountDeleter firebase_client.AccountDeleter   // nil without Firebase: accounts are only deleted from the database
	var pushSender firebase_client.PushSender           // nil without Firebase: notifications only reach the inbox
	var accountDisabler firebase_client.AccountDisabler // nil without Firebase: deactivated users are only rejected by the API
	if _, err := os.Stat(firebaseCredentialsFile); err == nil {
		firebaseClient, err := firebase_client.NewFirebaseClient(context.Background(), firebaseCredentialsFile)
		if err != nil {
			slog.Error("Error initializing Firebase", "error", err)
			os.Exit(1)
		}
		authMiddleware = auth_middleware.NewAuthMiddleware(firebaseClient)
		accountDeleter = firebaseClient
		pushSender = firebaseClient
		accountDisabler = firebaseClient
	} else {
		slog.Warn("Firebase credentials file not found; running without auth middleware for local development", "file", firebaseCredentialsFile)
		authMiddleware = func(next http.Handler) http.Handler { return next }
	}

	// Repositories
	eventRepository := postgres_repository.NewEventRepository(postgresDriver.Pool(), location)
	chatbotRepository := postgres_repository.NewChatbotRepository(postgresDriver.Pool())
	catalogueRepository := postgres_repository.NewCatalogueRepository(postgresDriver.Pool())
	signUpRepository := postgres_repository.NewSignUpRepository(postgresDriver.Pool(), location)
	ratingRepository := postgres_repository.NewRatingRepository(postgresDriver.Pool(), location)
	messageRepository := postgres_repository.NewMessageRepository(postgresDriver.Pool())
	authRepository := postgres_repository.NewAuthRepository(postgresDriver.Pool())
	userRepository := postgres_repository.NewUserRepository(postgresDriver.Pool())
	notificationRepository := postgres_repository.NewNotificationRepository(postgresDriver.Pool())
	preferenceRepository := postgres_repository.NewPreferenceRepository(postgresDriver.Pool(), location)
	xpService := xp_service.New(postgres_repository.NewXPRepository(postgresDriver.Pool()))
	congestionRepository := postgres_repository.NewCongestionRepository(postgresDriver.Pool())
	translationRepository := postgres_repository.NewTranslationRepository(postgresDriver.Pool())
	pushRepository := postgres_repository.NewPushRepository(postgresDriver.Pool())
	adminRepository := postgres_repository.NewAdminRepository(postgresDriver.Pool())
	reportRepository := postgres_repository.NewReportRepository(postgresDriver.Pool())
	moderationRepository := postgres_repository.NewModerationRepository(postgresDriver.Pool())

	// Services
	eventService := event_service.NewEventService(eventRepository, preferenceRepository, gencatClient, s3Client, talaiaClient).WithUserRepository(userRepository)
	assistantService := assistant_service.NewAssistantService(
		chatbotRepository, catalogueRepository, chatClient,
		func() time.Time { return time.Now().In(location) }, assistant_service.ReplyTimeout,
	).WithPreferences(preferenceRepository)
	signUpService := signup_service.NewSignUpService(signUpRepository, eventRepository, notificationRepository)
	calendarExportService := calendar_export_service.New(signUpRepository, calendarClient)
	ratingService := rating_service.NewRatingService(ratingRepository, eventRepository, userRepository)
	messageService := message_service.NewMessageService(messageRepository, eventRepository).WithAvatarSigner(s3Client)
	authService := auth_service.NewAuthService(authRepository).WithAvatarSigner(s3Client)
	userService := user_service.NewUserService(userRepository, notificationRepository, s3Client, accountDeleter).WithXPService(xpService)
	notificationService := notification_service.NewNotificationService(notificationRepository)
	preferenceService := preference_service.NewPreferenceService(preferenceRepository)
	congestionService := congestion_service.NewCongestionService(congestionRepository, time.Now, location, congestionK())
	passwordResetService := password_reset_service.NewPasswordResetService(userRepository, passwordResetSender(), time.Now)

	translationService := translation_service.NewTranslationService(translationRepository, translateClient())
	eventService.WithTranslationWarmer(translationService)
	pushService := push_service.NewPushService(pushRepository, pushSender)
	adminService := admin_service.NewAdminService(adminRepository).WithAvatarSigner(s3Client)
	reportService := report_service.NewReportService(reportRepository).WithAvatarSigner(s3Client)
	moderationService := moderation_service.NewModerationService(moderationRepository, reportService).WithAvatarSigner(s3Client)
	if accountDisabler != nil {
		moderationService.WithAccountDisabler(accountDisabler)
	}
	textModerator := newTextModerator(moderationRepository, chatClient)
	if textModerator != nil {
		eventService.WithTextModerator(textModerator)
	}

	// Handlers
	eventHandler := event_handler.NewEventHandler(eventService, authService).WithTranslator(translationService)
	assistantHandler := assistant_handler.NewAssistantHandler(assistantService, authService)
	signUpHandler := signup_handler.NewSignUpHandler(signUpService, authService).WithTranslator(translationService)
	agendaHandler := agenda_handler.NewAgendaHandler(calendarExportService, authService)
	ratingHandler := rating_handler.NewRatingHandler(ratingService, authService)
	messageHandler := message_handler.NewMessageHandler(messageService, authService)
	authHandler := auth_handler.NewAuthHandler(authService)
	userHandler := user_handler.NewUserHandler(userService, authService).WithTranslator(translationService).WithXPService(xpService)
	notificationHandler := notification_handler.NewNotificationHandler(notificationService).WithResolver(authService).WithTranslator(translationService)
	preferenceHandler := preference_handler.NewPreferenceHandler(preferenceService, authService).WithTranslator(translationService)
	congestionHandler := congestion_handler.NewCongestionHandler(congestionService)
	passwordResetHandler := password_reset_handler.NewPasswordResetHandler(passwordResetService)
	pushHandler := push_handler.NewPushHandler(pushService, authService)
	adminHandler := admin_handler.NewAdminHandler(moderationService)
	reportHandler := report_handler.NewReportHandler(reportService, authService)
	// Admin webapp (US #332): every /admin/* endpoint goes through RequireAdmin, after the auth middleware
	requireAdmin := admin_middleware.NewRequireAdmin(authService, adminService)
	adminGroup := router.NewAdminGroup(requireAdmin, adminHandler, reportHandler.AdminRoutes())

	// Initial data
	load := func() {
		if err := eventService.LoadOfficialEvents(context.Background(), gencatPageSize); err != nil {
			log.Printf("could not load official events: %v", err)
		}
		if err := eventService.LoadAstronomicalEvents(context.Background()); err != nil {
			log.Printf("could not load astronomical events: %v", err)
		}

		if textModerator != nil {
			checked, err := textModerator.Backfill(context.Background())
			if err != nil {
				log.Printf("could not check the text of the unofficial events (%d checked before the error): %v", checked, err)
			} else {
				log.Printf("checked the text of %d unofficial events", checked)
			}
		}

		ids, err := notificationService.CreateRatingReminders()
		if err != nil {
			log.Printf("could not load rating reminders: %v", err)
		}
		log.Printf("loaded %d rating reminders", len(ids))

		ids, err = notificationService.CreateRecommendations()
		if err != nil {
			log.Printf("could not load recommendation notifications: %v", err)
		}
		log.Printf("loaded %d recommendation notifications", len(ids))
	}

	go load()

	// Start goroutines
	runDaily(load)
	checkForReminders(5, func() {
		if nots, err := notificationService.CreateReminders(); err != nil {
			log.Printf("could not load reminders: %v", err)
		} else {
			log.Printf("loaded %d new reminders", len(nots))
		}
	})
	if pushSender != nil {
		interval := pushDispatchInterval()
		slog.Info("Pushing notifications through FCM", "interval", interval)
		runEvery(interval, func() {
			ctx, cancel := context.WithTimeout(context.Background(), interval)
			defer cancel()
			if delivered, err := pushService.DispatchPending(ctx); err != nil {
				slog.Error("could not push notifications", "error", err)
			} else if delivered > 0 {
				slog.Info("pushed notifications", "delivered", delivered)
			}
		})
	} else {
		slog.Warn("Firebase credentials file not found; notifications are not pushed, they only reach the inbox")
	}

	mux := http.NewServeMux()
	// Endpoints for Mobilicat: protected by an API key instead of a Firebase token, so they are not in the router
	mobilicatAPIKey := os.Getenv(mobilicatEnvAPIKey)
	if mobilicatAPIKey == "" {
		slog.Warn("Mobilicat API key not set; the congestion endpoint answers 503", "env", mobilicatEnvAPIKey)
	}
	mux.Handle(congestion_handler.EstimatePattern, apikey_middleware.New(mobilicatAPIKey)(http.HandlerFunc(congestionHandler.Estimate)))
	// Public endpoint: whoever forgot the password has no Firebase token. The CORS preflight goes through the router
	mux.Handle(password_reset_handler.ResetPattern, corsMiddleware(passwordResetRateLimit(http.HandlerFunc(passwordResetHandler.Reset))))
	mux.Handle("/", router.NewRouter(corsMiddleware, authMiddleware, userRateLimit, eventHandler, assistantHandler, signUpHandler, agendaHandler, ratingHandler, messageHandler, authHandler, notificationHandler, userHandler, preferenceHandler, pushHandler, reportHandler, adminGroup))

	// Server: HTTP/1.1 and HTTP/2 without TLS (h2c)
	protocols := new(http.Protocols)
	protocols.SetHTTP1(true)
	protocols.SetUnencryptedHTTP2(true)

	srv := &http.Server{
		Addr: ":" + port,
		// Every response has the security headers, also the ones outside the router, and every request is counted by
		// client IP before the auth middleware (issue #290)
		Handler:           security_headers_middleware.New()(ipRateLimit(mux)),
		Protocols:         protocols,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("listening on %s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

// newTextModerator returns the automatic check of the text of the unofficial events, or nil when TEXT_MODERATION=off.
func newTextModerator(store text_moderation_service.Store, chatClient groq_client.Client) *text_moderation_service.Moderator {
	switch mode := os.Getenv(textModerationEnv); mode {
	case "", "ai":
		return text_moderation_service.NewModerator(text_moderation_service.NewAIChecker(chatClient), store)
	case "lexical":
		return text_moderation_service.NewModerator(text_moderation_service.NewLexicalChecker(), store)
	case "off":
		log.Printf("%s=off: the text of the unofficial events is not checked", textModerationEnv)
		return nil
	default:
		log.Fatalf("invalid %s %q: use ai, lexical or off", textModerationEnv, mode)
		return nil
	}
}

// rateLimits returns the rate limit middlewares (issue #290): per client IP for every request (outside the router, so
// it also counts invalid tokens, Mobilicat and the 404s), per user inside the router (after the auth middleware), with
// limits of their own for the assistant (Groq) and the login, and per IP for the public password reset.
// With RATE_LIMIT=off they let every request through.
// TODO(DP-071): in memory, so each instance counts on its own; behind a reverse proxy set RATE_LIMIT_TRUST_PROXY=true.
func rateLimits() (ip, user, passwordReset func(http.Handler) http.Handler) {
	switch mode := os.Getenv(rateLimitEnv); mode {
	case "", "on":
	case "off":
		slog.Warn(rateLimitEnv + "=off: requests are not rate limited")
		noop := func(next http.Handler) http.Handler { return next }
		return noop, noop, noop
	default:
		log.Fatalf("invalid %s %q: use on or off", rateLimitEnv, mode)
	}

	trustProxy := false
	if value := os.Getenv(rateLimitEnvTrustProxy); value != "" {
		parsed, err := strconv.ParseBool(value)
		if err != nil {
			log.Fatalf("invalid %s %q: use true or false", rateLimitEnvTrustProxy, value)
		}
		trustProxy = parsed
	}
	slog.Info("Rate limit on", "trust-proxy", trustProxy)

	clientIP := rate_limit_middleware.ClientIP(trustProxy)
	limiter := func(policy rate_limit_middleware.Policy) *rate_limit_middleware.Limiter {
		return rate_limit_middleware.NewLimiter(policy, time.Now)
	}
	ip = rate_limit_middleware.New(limiter(rate_limit_middleware.IPPolicy), clientIP)
	user = rate_limit_middleware.ByRoute(
		limiter(rate_limit_middleware.UserPolicy),
		rate_limit_middleware.UserOrIP(clientIP),
		rate_limit_middleware.Rule{Method: http.MethodPost, Path: "/assistant/messages", Limiter: limiter(rate_limit_middleware.AssistantPolicy)},
		rate_limit_middleware.Rule{Method: http.MethodPost, Path: "/auth/sync", Limiter: limiter(rate_limit_middleware.LoginPolicy)},
	)
	passwordReset = rate_limit_middleware.New(limiter(rate_limit_middleware.PasswordResetPolicy), clientIP)
	return ip, user, passwordReset
}

// congestionK reads the optional constant of the congestion formula; invalid values use the default.
func congestionK() float64 {
	value := os.Getenv(mobilicatEnvCongestionK)
	if value == "" {
		return congestion_service.DefaultK
	}
	k, err := strconv.ParseFloat(value, 64)
	if err != nil || k <= 0 || math.IsNaN(k) || math.IsInf(k, 0) {
		slog.Warn("Invalid congestion constant; using the default", "env", mobilicatEnvCongestionK, "value", value, "default", congestion_service.DefaultK)
		return congestion_service.DefaultK
	}
	return k
}

// pushDispatchInterval reads how often the push outbox is dispatched; invalid values use the default.
func pushDispatchInterval() time.Duration {
	value := os.Getenv(pushEnvDispatchInterval)
	if value == "" {
		return defaultPushDispatchInterval
	}
	interval, err := time.ParseDuration(value)
	if err != nil || interval < time.Second {
		slog.Warn("Invalid push dispatch interval; using the default", "env", pushEnvDispatchInterval, "value", value, "default", defaultPushDispatchInterval)
		return defaultPushDispatchInterval
	}
	return interval
}

// translateClient returns the translator client; without TRANSLATOR_URL it is disabled and events keep their original text.
func translateClient() translate_client.Client {
	url := os.Getenv(translatorEnvURL)
	if url == "" {
		slog.Warn("Translator URL not set; events are not translated", "env", translatorEnvURL)
	}
	return translate_client.NewTranslatorClient(url, os.Getenv(translatorEnvAPIKey), nil)
}

// passwordResetSender returns the client that sends the password reset emails, or nil without the Web API key.
func passwordResetSender() firebase_client.PasswordResetSender {
	apiKey := os.Getenv(firebaseEnvWebAPIKey)
	if apiKey == "" {
		slog.Warn("Firebase Web API key not set; the password reset endpoint answers 503", "env", firebaseEnvWebAPIKey)
		return nil
	}
	return firebase_client.NewIdentityToolkitClient(apiKey, "", nil)
}

// getEnv returns the value of a required environment variable and exits if it is not set.
func getEnv(key string) string {
	value := os.Getenv(key)
	if value == "" {
		log.Fatalf("missing environment variable %s", key)
	}
	return value
}
