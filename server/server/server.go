package server

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
	"github.com/mattmacleod/mirror-2024/config"
	"github.com/mattmacleod/mirror-2024/server/api"
	"github.com/mattmacleod/mirror-2024/server/calendar"
	"github.com/mattmacleod/mirror-2024/server/westham"
)

// A Server is a wrapper around the main HTTP server
type Server struct {
	port   string
	router *gin.Engine
}

// NewServer returns a newly initialized server instance.
func NewServer() *Server {
	return &Server{
		port:   config.Port(),
		router: gin.New(),
	}
}

// Start launches the HTTP server. This method will not return until the server
// is shutdown, or fails to start.
func (s *Server) Start() error {
	// First setup the static handlers. This order is required, otherwise Gin
	// complains about thread safety.
	s.addStaticHandler()

	// Set up new router with own log handler
	s.router.Use(gin.LoggerWithFormatter(loggingHandler))
	s.router.Use(gin.Recovery())

	addr := fmt.Sprintf(":%v", s.port)
	slog.Info("starting UI server", "address", addr)

	// Add additional middleware and handlers
	s.addCORSHandler()
	s.addCompressionMiddleware()
	s.addUIHandler()
	s.add404Handler()

	// The calendar is only shown on mirrors that have a URL configured
	var cal *calendar.Calendar
	if config.CalendarURL() != "" {
		var err error
		if cal, err = calendar.New(config.CalendarURL()); err != nil {
			return err
		}
		slog.Info("calendar is enabled")
	}

	// Add API routes
	api.AddRoutes(
		s.router,
		cal,
		westham.New(),
	)

	return s.listenAndServe(addr)
}

// Add CORS header handling
func (s *Server) addCORSHandler() {
	s.router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	})
}

// Add compression middleware, skipping compression for assets (these are
// precompressed and served directly by the filesystem)
func (s *Server) addCompressionMiddleware() {
	s.router.Use(
		gzip.Gzip(
			gzip.BestCompression,
			gzip.WithExcludedPaths([]string{"/assets/"}),
			gzip.WithExcludedExtensions([]string{
				".png", ".gif", ".jpeg", ".jpg", ".woff", ".woff2",
			}),
		),
	)
}

// Add 404 handler for unknown routes
func (s *Server) add404Handler() {
	s.router.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path
		if strings.HasPrefix(path, "/api") {
			c.JSON(http.StatusNotFound, map[string]interface{}{"Error": "Endpoint not found"})
		} else {
			c.String(http.StatusNotFound, "404 not found")
		}
	})
}

// Start a HTTP listener and handle requests. Blocks until the server is stopped.
func (s *Server) listenAndServe(listenSpec string) error {
	quit, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv := &http.Server{Addr: listenSpec, Handler: s.router}
	failed := make(chan error, 1)
	go func() {
		failed <- srv.ListenAndServe()
	}()

	select {
	case err := <-failed:
		return err
	case <-quit.Done():
		slog.Info("shutting down")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return srv.Shutdown(ctx)
}
