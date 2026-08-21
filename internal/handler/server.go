// Package handler 实现 HTTP 处理器层。
package handler

import (
	"errors"
	"net/http"
	"runtime/debug"
	"strconv"
	"sync"
	"time"

	"insurance/internal/config"
	"insurance/internal/model"
	"insurance/internal/service"
	"insurance/internal/store"
	"insurance/pkg/httpx"
	"insurance/pkg/logger"
)

type Server struct {
	svc          *service.Service
	log          *logger.Logger
	cfg          *config.Config
	globalBucket *tokenBucket
	ipBuckets    map[string]*tokenBucket
	ipMu         sync.Mutex
}

func NewServer(svc *service.Service, log *logger.Logger, cfg *config.Config) *Server {
	return &Server{
		svc:          svc,
		log:          log,
		cfg:          cfg,
		globalBucket: newTokenBucket(200, time.Second),
		ipBuckets:    make(map[string]*tokenBucket),
	}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	s.registerProductRoutes(mux)
	s.registerCustomerRoutes(mux)
	s.registerAgentRoutes(mux)
	s.registerPolicyRoutes(mux)
	s.registerPaymentRoutes(mux)
	s.registerClaimRoutes(mux)
	s.registerCommissionRoutes(mux)
	s.registerStatsRoutes(mux)
	return s.loggingMiddleware(s.recoveryMiddleware(s.authMiddleware(s.rateLimitMiddleware(mux))))
}

func (s *Server) maxPageSize() int {
	if s.cfg != nil && s.cfg.MaxPageSize > 0 {
		return s.cfg.MaxPageSize
	}
	return 100
}

func (s *Server) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		s.log.Infof("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}

func (s *Server) recoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				s.log.Errorf("panic: %v\n%s", rec, debug.Stack())
				httpx.InternalError(w, "服务器内部错误")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case model.IsValidationError(err):
		httpx.BadRequest(w, err.Error())
	case errors.Is(err, store.ErrNotFound):
		httpx.NotFound(w, err.Error())
	case errors.Is(err, store.ErrConflict):
		httpx.Conflict(w, err.Error())
	default:
		httpx.InternalError(w, err.Error())
	}
}

func parseInt64(s string) int64 {
	if s == "" {
		return 0
	}
	n, _ := strconv.ParseInt(s, 10, 64)
	return n
}
