package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/Wibjibit/Sparq-Star/internal/helperclient"
)

const shutdownGrace = 10 * time.Second

type Server struct {
	cfg    Config
	log    *slog.Logger
	helper *helperclient.Client
	http   *http.Server
}

func NewServer(cfg Config, logger *slog.Logger) (*Server, error) {
	if logger == nil {
		return nil, errors.New("logger is required")
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handleHealthz)

	s := &Server{
		cfg:    cfg,
		log:    logger,
		helper: helperclient.New(cfg.Helper.Socket),
		http: &http.Server{
			Addr:              cfg.Web.Bind,
			Handler:           mux,
			ReadHeaderTimeout: 5 * time.Second,
		},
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

	serveErr := make(chan error, 1)
	go func() {
		if err := s.http.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serveErr <- err
			return
		}
		serveErr <- nil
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
	}
}

func handleHealthz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}
