package db

import (
	"context"
	"fmt"
	"log"

	"github.com/kevjiang64/gopher-social/internal/store"
)

func Seed(store *store.Storage) {

	ctx := context.Background()

	users := generateUsers(100)

	for _, user := range users {
		if err := store.Users.Create(ctx, user); err != nil {
			log.Println("Error creating user:", err)
			return
		}
	}

	posts := generatePosts(100, users)

	for _, post := range posts {
		if err := store.Posts.Create(ctx, post); err != nil {
			log.Println("Error creating post:", err)
			return
		}
	}

	comments := generateComments(100, users, posts)
	for _, comment := range comments {
		if err := store.Comments.Create(ctx, comment); err != nil {
			log.Println("Error creating comment:", err)
			return
		}
	}

	log.Println("Seed completed")
}

func generateUsers(count int) []*store.User {
	users := make([]*store.User, count)

	for i := range count {
		users[i] = &store.User{
			Username: fmt.Sprintf("user%d", i),
			Email:    fmt.Sprintf("user%d@example.com", i),
			Password: fmt.Sprintf("password%d", i),
		}
	}
	return users
}

func generatePosts(count int, users []*store.User) []*store.Post {
	posts := make([]*store.Post, count)
	for i := range count {
		posts[i] = &store.Post{
			Title:   fmt.Sprintf("post%d", i),
			Content: fmt.Sprintf("content%d", i),
			UserID:  users[i%len(users)].ID,
			Tags:    []string{fmt.Sprintf("tag%d", i)},
		}
	}
	return posts
}

func generateComments(count int, users []*store.User, posts []*store.Post) []*store.Comment {
	comments := make([]*store.Comment, count)
	for i := range count {
		comments[i] = &store.Comment{
			PostID:  posts[i%len(posts)].ID,
			UserID:  int64(users[i%len(users)].ID),
			Content: fmt.Sprintf("comment%d", i),
		}
	}
	return comments
}
