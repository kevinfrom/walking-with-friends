package leaderboard

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"
)

const (
	flushEvery   = time.Second
	flushTimeout = 5 * time.Second
)

// Entry is one row of the leaderboard
type Entry struct {
	Name   string `json:"name"`
	Points int64  `json:"points"`
}

// Gain is points earned by one player
type Gain struct {
	PlayerID uuid.UUID
	Name     string
	Points   int64
}

// Store persists points. Implementation must be safe for concurrent use.
type Store interface {
	// Add applies the whole batch or nothing, so a failed batch can be retried.
	// Each player appears at most once per batch.
	Add(ctx context.Context, gains []Gain) error
	// Top returns the highest totals first.
	Top(ctx context.Context, limit int) ([]Entry, error)
}

type Service struct {
	store   Store
	logger  *slog.Logger
	mu      sync.Mutex
	pending map[uuid.UUID]Gain
}

func NewService(store Store, logger *slog.Logger) *Service {
	return &Service{
		store:   store,
		logger:  logger,
		pending: map[uuid.UUID]Gain{},
	}
}

// Add queues points in memory. It never waits for the store.
func (s *Service) Add(playerID uuid.UUID, name string, points int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	points += s.pending[playerID].Points
	s.pending[playerID] = Gain{
		PlayerID: playerID,
		Name:     name,
		Points:   points,
	}
}

func (s *Service) Top(ctx context.Context, limit int) ([]Entry, error) {
	return s.store.Top(ctx, limit)
}

// Run saved queued points every second, and once more when ctx is cancelled.
func (s *Service) Run(ctx context.Context) {
	ticker := time.NewTicker(flushEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			s.flushAndLog()
			return
		case <-ticker.C:
			s.flushAndLog()
		}
	}
}

func (s *Service) flushAndLog() {
	ctx, cancel := context.WithTimeout(context.Background(), flushTimeout)
	defer cancel()
	if err := s.Flush(ctx); err != nil {
		s.logger.Error("could not save points", "err", err)
	}
}

// Flush saves queued points now. On failure they stay queued.
func (s *Service) Flush(ctx context.Context) error {
	s.mu.Lock()
	batch := make([]Gain, 0, len(s.pending))
	for _, g := range s.pending {
		batch = append(batch, g)
	}
	clear(s.pending)
	s.mu.Unlock()

	if len(batch) == 0 {
		return nil
	}
	err := s.store.Add(ctx, batch)
	if err != nil {
		s.requeue(batch)
	}
	return err
}

func (s *Service) requeue(batch []Gain) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, g := range batch {
		if newer, ok := s.pending[g.PlayerID]; ok {
			g.Name = newer.Name
			g.Points += newer.Points
		}
		s.pending[g.PlayerID] = g
	}
}
