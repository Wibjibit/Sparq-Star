package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	sparq "github.com/Wibjibit/Sparq-Star"
	"github.com/Wibjibit/Sparq-Star/internal/daemons/mmdvmhost"
	"github.com/Wibjibit/Sparq-Star/internal/db"
	"github.com/Wibjibit/Sparq-Star/internal/db/repo"
	"github.com/Wibjibit/Sparq-Star/internal/helperclient"
	"github.com/Wibjibit/Sparq-Star/internal/http/handlers"
	"github.com/Wibjibit/Sparq-Star/internal/http/render"
	"github.com/Wibjibit/Sparq-Star/internal/sse"
	"github.com/Wibjibit/Sparq-Star/internal/sysinfo"
)

const shutdownGrace = 10 * time.Second

type Server struct {
	cfg       Config
	log       *slog.Logger
	helper    *helperclient.Client
	http      *http.Server
	db        *db.DB
	hub       *sse.Hub
	pipeline  *callPipeline
	sysPubl   *sse.SystemPublisher
}

func NewServer(cfg Config, logger *slog.Logger) (*Server, error) {
	if logger == nil {
		return nil, errors.New("logger is required")
	}

	render.SetVersion(Version)
	r, err := render.NewRenderer()
	if err != nil {
		return nil, fmt.Errorf("render init: %w", err)
	}

	helper := helperclient.New(cfg.Helper.Socket)
	h := handlers.New(r, helper, logger)
	h.HelperHostlists = helper
	// Phase 6a: bind Agent A's sysinfo.Reader and Agent C's helper
	// SystemInfo RPC for /api/v1/system/info and /events/system.
	h.Sysinfo = sysinfo.NewReader()
	h.HelperSystem = helper

	s := &Server{
		cfg:    cfg,
		log:    logger,
		helper: helper,
	}

	if cfg.DB.Path != "" {
		d, err := db.Open(cfg.DB.Path, logger)
		if err != nil {
			return nil, fmt.Errorf("db open: %w", err)
		}
		if err := db.Migrate(context.Background(), d, sparq.MigrationsFS, "migrations"); err != nil {
			_ = d.Close()
			return nil, fmt.Errorf("db migrate: %w", err)
		}
		s.db = d

		hub := sse.NewHub(logger)
		s.hub = hub

		calls := repo.New(d)
		h.WithSSE(hub, calls)

		if cfg.MMDVM.Enabled {
			watcher := mmdvmhost.NewWatcher(
				cfg.MMDVM.LogDir,
				logger,
				nil,
				mmdvmhost.WithPattern(cfg.MMDVM.LogPattern),
			)
			parser := mmdvmhost.NewParser(logger)
			s.pipeline = newCallPipeline(logger, watcher, parser, calls, hub.Channel("calls"))
		}

		// Phase 6a: /events/system publisher. Uses the same Reader and
		// helper SystemInfo RPC the one-shot REST endpoint wires above.
		s.sysPubl = &sse.SystemPublisher{
			Reader: h.Sysinfo,
			Helper: helper,
			Hub:    hub,
			Log:    logger,
		}
	}

	mux := http.NewServeMux()
	if err := registerRoutes(mux, h); err != nil {
		if s.db != nil {
			_ = s.db.Close()
		}
		return nil, fmt.Errorf("register routes: %w", err)
	}

	s.http = &http.Server{
		Addr:              cfg.Web.Bind,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	return s, nil
}

// Run blocks until ctx is cancelled or the HTTP server errors. When ctx is
// cancelled it triggers a graceful shutdown with a 10 s drain window.
func (s *Server) Run(ctx context.Context) error {
	ln, err := net.Listen("tcp", s.cfg.Web.Bind)
	if err != nil {
		return fmt.Errorf("listen %s: %w", s.cfg.Web.Bind, err)
	}
	s.log.Info("sparq-web listening", "addr", s.cfg.Web.Bind, "helper", s.cfg.Helper.Socket)

	pipelineErr := make(chan error, 1)
	if s.pipeline != nil {
		go func() {
			if err := s.pipeline.Run(ctx); err != nil {
				s.log.Error("call pipeline exited", "err", err)
				pipelineErr <- err
				return
			}
			pipelineErr <- nil
		}()
	}

	if s.sysPubl != nil {
		go func() {
			if err := s.sysPubl.Run(ctx); err != nil {
				s.log.Error("system publisher exited", "err", err)
			}
		}()
	}

	serveErr := make(chan error, 1)
	go func() {
		if err := s.http.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serveErr <- err
			return
		}
		serveErr <- nil
	}()

	defer func() {
		if s.db != nil {
			_ = s.db.Close()
		}
	}()

	select {
	case <-ctx.Done():
		s.log.Info("shutdown signal received, draining", "grace", shutdownGrace)
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownGrace)
		defer cancel()
		if err := s.http.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown: %w", err)
		}
		return nil
	case err := <-serveErr:
		return err
	case err := <-pipelineErr:
		return err
	}
}
