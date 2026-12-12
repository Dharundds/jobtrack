package api

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"github.com/dharundds/jobtrack/internal/api/handlers"
	"github.com/dharundds/jobtrack/internal/api/middleware"
	"github.com/dharundds/jobtrack/internal/auth"
	"github.com/dharundds/jobtrack/internal/config"
	"github.com/dharundds/jobtrack/internal/logging"
	"github.com/dharundds/jobtrack/internal/store"
	syncworker "github.com/dharundds/jobtrack/internal/sync"
)

type Server struct {
	engine *gin.Engine
	cfg    *config.Config
}

func NewServer(cfg *config.Config, st *store.Store, worker *syncworker.Worker) *Server {
	if cfg.IsDev() {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.SetTrustedProxies([]string{"127.0.0.1", "::1"})
	r.Use(middleware.RequestID())
	r.Use(middleware.RequestLog())
	r.Use(middleware.Recovery())
	r.Use(middleware.ErrorHandler())

	sessionStore := cookie.NewStore(cfg.SessionSecret)
	sessionStore.Options(sessions.Options{
		Path:     "/",
		MaxAge:   86400 * 30,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	r.Use(sessions.Sessions("jobtrack_session", sessionStore))
	r.Use(sessionOptions())

	if cfg.IsDev() {
		r.Use(cors.New(cors.Config{
			AllowOrigins:     []string{"http://localhost:5173", "http://127.0.0.1:5173"},
			AllowMethods:     []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
			AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Request-ID"},
			AllowCredentials: true,
		}))
	}

	authSvc := auth.NewService(cfg.GoogleClientID, cfg.GoogleClientSecret, cfg.GoogleRedirectURL)
	log := logging.L()

	health := &handlers.HealthHandler{Store: st}
	authH := &handlers.AuthHandler{
		Cfg:   cfg,
		Auth:  authSvc,
		Store: st,
		Log:   log,
	}
	syncH := &handlers.SyncHandler{Worker: worker}
	classifyLLMH := &handlers.ClassifyLLMHandler{Worker: worker, Store: st}
	appsH := &handlers.ApplicationsHandler{Store: st, Cfg: cfg}
	rulesH := &handlers.RulesHandler{Store: st}
	statsH := &handlers.StatsHandler{Store: st}
	settingsH := &handlers.SettingsHandler{Store: st, Cfg: cfg}

	apiGroup := r.Group("/api")
	apiGroup.GET("/health", health.Get)
	apiGroup.GET("/auth/status", authH.Status)

	protected := apiGroup.Group("")
	protected.Use(middleware.RequireAccount(st))
	protected.POST("/sync", middleware.BlockInDemo(cfg.DemoMode), syncH.Trigger)
	protected.GET("/sync/status", syncH.Status)
	protected.GET("/classify/llm/pending", classifyLLMH.Pending)
	protected.POST("/classify/llm", middleware.BlockInDemo(cfg.DemoMode), classifyLLMH.Trigger)
	protected.POST("/classify/llm/cancel", classifyLLMH.Cancel)

	protected.GET("/applications", appsH.List)
	protected.GET("/applications/:id", appsH.Get)
	protected.PATCH("/applications/:id", appsH.Patch)
	protected.POST("/applications/:id/review-llm", middleware.BlockInDemo(cfg.DemoMode), appsH.ReviewWithLLM)
	protected.DELETE("/applications/:id", appsH.Delete)
	protected.POST("/applications/:id/messages/:mid/split", appsH.SplitMessage)
	protected.DELETE("/applications/:id/messages/:mid", appsH.IgnoreMessage)
	protected.POST("/applications/merge", appsH.Merge)
	protected.POST("/applications/regroup", appsH.Regroup)

	protected.GET("/rules", rulesH.List)
	protected.POST("/rules", rulesH.Create)
	protected.PATCH("/rules/:id", rulesH.Patch)
	protected.DELETE("/rules/:id", rulesH.Delete)

	protected.GET("/stats", statsH.Get)
	protected.GET("/settings", settingsH.Get)
	protected.PATCH("/settings", middleware.BlockInDemo(cfg.DemoMode), settingsH.Patch)
	protected.POST("/settings/llm/test", middleware.BlockInDemo(cfg.DemoMode), settingsH.TestLLM)

	authRoutes := r.Group("/auth")
	authRoutes.GET("/login", middleware.BlockInDemo(cfg.DemoMode), authH.Login)
	authRoutes.GET("/callback", authH.Callback)
	authRoutes.POST("/logout", middleware.BlockInDemo(cfg.DemoMode), authH.Logout)

	serveSPA(r, envOr("WEB_DIST", "web/dist"))

	return &Server{engine: r, cfg: cfg}
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// serveSPA serves the built React app from dir (if it exists) with an index.html
// fallback for client-side routes. API and auth paths keep returning 404s as-is.
func serveSPA(r *gin.Engine, dir string) {
	index := filepath.Join(dir, "index.html")
	if _, err := os.Stat(index); err != nil {
		return
	}
	root := filepath.Clean(dir)
	r.NoRoute(func(c *gin.Context) {
		p := c.Request.URL.Path
		if strings.HasPrefix(p, "/api/") || strings.HasPrefix(p, "/auth/") ||
			(c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead) {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		file := filepath.Join(root, filepath.Clean("/"+p))
		if st, err := os.Stat(file); err == nil && !st.IsDir() {
			c.File(file)
			return
		}
		c.File(index)
	})
}

func sessionOptions() gin.HandlerFunc {
	return func(c *gin.Context) {
		sess := sessions.Default(c)
		sess.Options(sessions.Options{
			Path:     "/",
			MaxAge:   86400 * 30,
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
			Secure:   auth.SecureCookie(c.Request),
		})
		c.Next()
	}
}

func (s *Server) Engine() *gin.Engine {
	return s.engine
}
