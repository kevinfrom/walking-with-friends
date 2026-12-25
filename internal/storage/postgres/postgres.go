package postgres

import (
	"context"

	"walking-with-friends/internal/leaderboard"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ leaderboard.Store = (*Store)(nil)

const schema = `
CREATE TABLE IF NOT EXISTS player_scores (
	player_id uuid PRIMARY KEY,
	name text NOT NULL,
	points bigint NOT NULL	
)`

type Store struct {
	pool *pgxpool.Pool
}

// Open connects and creates the table if needed.
func Open(ctx context.Context, url string) (*Store, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	if _, err := pool.Exec(ctx, schema); err != nil {
		pool.Close()
		return nil, err
	}
	return &Store{pool: pool}, nil
}

func (s *Store) Close() {
	s.pool.Close()
}

func (s *Store) Add(ctx context.Context, gains []leaderboard.Gain) error {
	ids := make([]string, len(gains))
	names := make([]string, len(gains))
	points := make([]int64, len(gains))
	for i, g := range gains {
		ids[i], names[i], points[i] = g.PlayerID.String(), g.Name, g.Points
	}

	// One statement, so points and notification succeed or fail together
	_, err := s.pool.Exec(ctx, `
		WITH saved AS (
			INSERT INTO player_scores (player_id, name, points)
			SELECT * FROM unnest($1::text[]::uuid[], $2::text[], $3::bigint[])
			ON CONFLICT (player_id) DO UPDATE
			SET name = EXCLUDED.name,
				points = player_scores.points + EXCLUDED.points
		)
		SELECT pg_notify('leaderboard', '')`, ids, names, points)
	return err
}

func (s *Store) Top(ctx context.Context, limit int) ([]leaderboard.Entry, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT name, points FROM player_scores
		ORDER BY points DESC, name
		LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[leaderboard.Entry])
}

// Watch calls onChange once when it starts listening, then after every save.
// It blocks until ctx is cancelled or the connection fails.
func (s *Store) Watch(ctx context.Context, onChange func()) error {
	conn, err := s.pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()

	if _, err := conn.Exec(ctx, "LISTEN leaderboard"); err != nil {
		return err
	}
	for {
		onChange()
		if _, err := conn.Conn().WaitForNotification(ctx); err != nil {
			return err
		}
	}
}
