package leaderboard_test

import (
	"context"
	"log/slog"
	"slices"
	"testing"

	"walking-with-friends/internal/leaderboard"
	"walking-with-friends/internal/storage/memory"

	"github.com/google/uuid"
)

func TestTopAfterFlush(t *testing.T) {
	ctx := context.Background()
	s := leaderboard.NewService(memory.New(), slog.New(slog.DiscardHandler))

	kevin, otherKevin := uuid.New(), uuid.New()
	s.Add(kevin, "Kevin", 1)
	s.Add(otherKevin, "Kevin", 1)
	s.Add(kevin, "Kev", 1) // renamed, keeps points
	if err := s.Flush(ctx); err != nil {
		t.Fatal(err)
	}

	got, err := s.Top(ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	want := []leaderboard.Entry{{Name: "Kev", Points: 2}, {Name: "Kevin", Points: 1}}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
