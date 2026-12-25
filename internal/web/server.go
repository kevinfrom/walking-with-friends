package web

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"
	"walking-with-friends/internal/leaderboard"
)

const (
	topLimit     = 10
	queryTimeout = 5 * time.Second
	retryEvery   = 2 * time.Second
	pingEvery    = 15 * time.Second
)

//go:embed index.html
var indexHTML []byte

type Leaderboard interface {
	Top(ctx context.Context, limit int) ([]leaderboard.Entry, error)
}

type Server struct {
	board  Leaderboard
	logger *slog.Logger
	mu     sync.Mutex
	latest []byte
	subs   map[chan []byte]struct{}
}

func New(board Leaderboard, logger *slog.Logger) *Server {
	return &Server{
		board:  board,
		logger: logger,
		subs:   map[chan []byte]struct{}{},
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.index)
	mux.HandleFunc("GET /api/leaderboard", s.leaderboard)
	mux.HandleFunc("GET /api/leaderboard/events", s.events)
	return mux
}

func (s *Server) Run(ctx context.Context, watch func(context.Context, func()) error) {
	for {
		err := watch(ctx, func() { s.refresh(ctx) })
		if ctx.Err() != nil {
			return
		}
		s.logger.Error("lost leaderboard updates, retrying", "err", err)
		select {
		case <-ctx.Done():
			return
		case <-time.After(retryEvery):
		}
	}
}

func (s *Server) refresh(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	entries, err := s.board.Top(ctx, topLimit)
	if err != nil {
		s.logger.Error("could not load leaderboard", "err", err)
		return
	}
	data, err := json.Marshal(entries)
	if err != nil {
		s.logger.Error("could not encode leaderboard", "err", err)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.latest = data
	for ch := range s.subs {
		select {
		case <-ch: // slow browser, replace the old update
		default:
		}
		ch <- data
	}
	s.logger.Debug("leaderboard updated", "browsers", len(s.subs))
}

func (s *Server) subscribe() chan []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	ch := make(chan []byte, 1)
	if s.latest != nil {
		ch <- s.latest
	}
	s.subs[ch] = struct{}{}
	return ch
}

func (s *Server) unsubscribe(ch chan []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.subs, ch)
}

func (s *Server) index(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(indexHTML)
}

func (s *Server) leaderboard(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	data := s.latest
	s.mu.Unlock()
	if data == nil {
		http.Error(w, "leaderboard not loaded yet", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	rc := http.NewResponseController(w)

	ch := s.subscribe()
	defer s.unsubscribe(ch)
	ping := time.NewTicker(pingEvery)
	defer ping.Stop()

	for {
		var err error
		select {
		case <-r.Context().Done():
			return
		case data := <-ch:
			_, err = fmt.Fprintf(w, "data: %s\n\n", data)
		case <-ping.C:
			_, err = fmt.Fprintf(w, ": ping\n\n")
		}
		if err != nil || rc.Flush() != nil {
			return
		}
	}
}
