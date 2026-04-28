package store

import (
	"context"
	"database/sql"
	"time"
)

type Follower struct {
	UserID     int64  `json:"user_id"`
	FollowerID int64  `json:"follower_id"`
	CreatedAt  string `json:"created_at"`
}

type FollowersStore struct {
	db *sql.DB
}

func NewFollowersStore(db *sql.DB) *FollowersStore {
	return &FollowersStore{db: db}
}

func (s *FollowersStore) Follow(ctx context.Context, userID int64, followerID int64) error {

	query := `Insert into followers (user_id, follower_id) values ($1, $2)`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := s.db.ExecContext(ctx, query, userID, followerID)

	return err
}

func (s *FollowersStore) Unfollow(ctx context.Context, userID int64, followerID int64) error {
	query := `Delete from followers where user_id = $1 and follower_id = $2`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	_, err := s.db.ExecContext(ctx, query, userID, followerID)

	return err
}
