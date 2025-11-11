package session

import (
	"context"

	"github.com/emicklei/go-restful/v3"
	"github.com/kuzane/devops/model"
)

type ContextKey string

const (
	UsernameKey ContextKey = "ctx_user_username"
	UserIDKey   ContextKey = "ctx_user_id"
	UserKey     ContextKey = "ctx_user_user"
)

func SetUsernameToContext(req *restful.Request, username string) {
	ctx := context.WithValue(req.Request.Context(), UsernameKey, username)
	req.Request = req.Request.WithContext(ctx)
}

func SetUserToContext(req *restful.Request, user *model.User) {
	ctx := context.WithValue(req.Request.Context(), UserKey, user)
	req.Request = req.Request.WithContext(ctx)
}

func SetUserIDKeyToContext(req *restful.Request, id int64) {
	ctx := context.WithValue(req.Request.Context(), UserIDKey, id)
	req.Request = req.Request.WithContext(ctx)
}

func GetUserFromContext(req *restful.Request) *model.User {
	ctx := req.Request.Context()
	user, ok := ctx.Value(UserKey).(*model.User)
	if !ok {
		return nil
	}

	return user
}

func GetUsernameFromContext(req *restful.Request) string {
	ctx := req.Request.Context()
	username, ok := ctx.Value(UsernameKey).(string)
	if !ok {
		return "anonymous"
	}

	return username
}

func GetUserIDFromContext(req *restful.Request) int64 {
	ctx := req.Request.Context()
	userID, ok := ctx.Value(UserIDKey).(int64)
	if !ok {
		return -1
	}

	return userID
}
