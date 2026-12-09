package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dharundds/jobtrack/internal/api"
	"github.com/dharundds/jobtrack/internal/auth"
	"github.com/dharundds/jobtrack/internal/classify"
	"github.com/dharundds/jobtrack/internal/config"
	"github.com/dharundds/jobtrack/internal/demo"
	"github.com/dharundds/jobtrack/internal/logging"
	"github.com/dharundds/jobtrack/internal/store"
	syncworker "github.com/dharundds/jobtrack/internal/sync"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		os.Stderr.WriteString("configuration error: " + err.Error() + "\n")
		os.Exit(1)
	}

	log := logging.Setup(cfg.LogLevel, cfg.LogFormat)
	log.Info().
		Str("app_env", cfg.AppEnv).
		Str("listen", cfg.ListenAddr()).
		Msg("starting jobtrack")

	st, err := store.Open(cfg.DBPath)
	if err != nil {
		log.Fatal().Err(err).Msg("open database")
	}
	defer st.Close()

	if err := store.RunMigrations(st.DB, "migrations"); err != nil {
		log.Fatal().Err(err).Msg("run migrations")
	}
	log.Info().Str("path", cfg.DBPath).Msg("database ready")

	if cfg.DemoMode {
		seeded, err := demo.Seed(context.Background(), st)
		if err != nil {
			log.Fatal().Err(err).Msg("seed demo data")
		}
		log.Info().Bool("seeded", seeded).Msg("demo mode: using fictional data, Gmail and LLM actions are disabled")
	}

	// Status rules change between releases; refresh stored statuses from timelines.
	if apps, err := st.ListApplications(context.Background()); err == nil {
		for _, a := range apps {
			if err := classify.RecomputeApplicationStatusFromEvents(context.Background(), st, a.ID); err != nil {
				log.Warn().Err(err).Int64("application_id", a.ID).Msg("recompute status")
			}
		}
	}

	authSvc := auth.NewService(cfg.GoogleClientID, cfg.GoogleClientSecret, cfg.GoogleRedirectURL)
	worker := syncworker.NewWorker(cfg, st, authSvc, log)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if !cfg.DemoMode {
		go worker.Start(ctx)
	}

	srv := api.NewServer(cfg, st, worker)

	go func() {
		if err := srv.Engine().Run(cfg.ListenAddr()); err != nil {
			log.Fatal().Err(err).Msg("http server")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("shutting down")
	cancel()
	time.Sleep(500 * time.Millisecond)
}
