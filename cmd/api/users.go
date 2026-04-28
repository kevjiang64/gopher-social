package main

import (
	"context"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/kevjiang64/gopher-social/internal/store"
)

type contextKey string

const userContextKey = contextKey("user")

func (app *application) getUserHandler(w http.ResponseWriter, r *http.Request) {

	user := getUserFromContext(r)

	if err := app.errorResponse(w, http.StatusOK, user); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}

func (app *application) followUserHandler(w http.ResponseWriter, r *http.Request) {

	followedUser := getUserFromContext(r)

	hardCodedUserID := 1

	if err := app.store.Followers.Follow(r.Context(), int64(followedUser.ID), int64(hardCodedUserID)); err != nil {
		app.internalServerError(w, r, err)
		return
	}

	if err := app.errorResponse(w, http.StatusNoContent, nil); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}

func (app *application) unfollowUserHandler(w http.ResponseWriter, r *http.Request) {
	followedUser := getUserFromContext(r)

	hardCodedUserID := 1
	if err := app.store.Followers.Unfollow(r.Context(), int64(followedUser.ID), int64(hardCodedUserID)); err != nil {
		app.internalServerError(w, r, err)
		return
	}
	if err := app.errorResponse(w, http.StatusNoContent, nil); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}

func (app *application) userContextMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, err := strconv.ParseInt(chi.URLParam(r, "userId"), 10, 64)

		if err != nil {
			app.badRequestResponse(w, r, err)
			return
		}

		ctx := r.Context()

		user, err := app.store.Users.Get(ctx, userID)
		if err != nil {
			switch err {
			case store.ErrRecordNotFound:
				app.notFoundResponse(w, r, err)
				return
			default:
				app.internalServerError(w, r, err)
				return
			}
		}

		ctx = context.WithValue(ctx, userContextKey, user)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func getUserFromContext(r *http.Request) *store.User {
	return r.Context().Value(userContextKey).(*store.User)
}
