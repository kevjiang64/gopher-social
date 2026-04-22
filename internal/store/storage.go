package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

var (
	ErrRecordNotFound = errors.New("record not found")
	QueryTimeout      = time.Second * 5
)

type Storage struct {
	Posts interface {
		Create(ctx context.Context, post *Post) error
		GetById(ctx context.Context, postId int64) (*Post, error)
		Delete(ctx context.Context, postId int64) error
		Update(ctx context.Context, post *Post) error
	}
	Users interface {
		Create(ctx context.Context, user *User) error
	}
	Comments interface {
		GetByPostID(ctx context.Context, postID int64) ([]Comment, error)
		Create(ctx context.Context, comment *Comment) error
	}
}

func NewStorage(db *sql.DB) *Storage {
	return &Storage{
		Posts:    NewPostsStore(db),
		Users:    NewUsersStore(db),
		Comments: NewCommentsStore(db),
	}
}
