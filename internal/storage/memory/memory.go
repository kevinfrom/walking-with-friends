package memory

import (
	"cmp"
	"context"
	"slices"
	"sync"

	"walking-with-friends/internal/leaderboard"

	"github.com/google/uuid"
)

var _ leaderboard.Store = (*Store)(nil)

type Store struct {
	mu      sync.Mutex
	entries map[uuid.UUID]leaderboard.Entry
}

func New() *Store {
	return &Store{
		entries: map[uuid.UUID]leaderboard.Entry{},
	}
}

func (s *Store) Add(_ context.Context, gains []leaderboard.Gain) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, g := range gains {
		total := s.entries[g.PlayerID].Points + g.Points
		s.entries[g.PlayerID] = leaderboard.Entry{Name: g.Name, Points: total}
	}
	return nil
}

func (s *Store) Top(_ context.Context, limit int) ([]leaderboard.Entry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entries := make([]leaderboard.Entry, 0, len(s.entries))
	for _, e := range s.entries {
		entries = append(entries, e)
	}
	slices.SortFunc(entries, func(a, b leaderboard.Entry) int {
		return cmp.Or(cmp.Compare(b.Points, a.Points), cmp.Compare(a.Name, b.Name))
	})
	return entries[:min(limit, len(entries))], nil
}
