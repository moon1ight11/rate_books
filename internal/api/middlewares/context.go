package middlewares

import (
	"context"

	"github.com/google/uuid"
)

type ctxKey int

const (
	ctxUserID ctxKey = iota
	ctxIsAdmin
	ctxRequestID
	ctxCSRFToken
)

type AuthUser struct {
	ID      uuid.UUID
	IsAdmin bool
}

func WithUser(ctx context.Context, u AuthUser) context.Context {
	ctx = context.WithValue(ctx, ctxUserID, u.ID)
	ctx = context.WithValue(ctx, ctxIsAdmin, u.IsAdmin)
	return ctx
}

func UserFromCtx(ctx context.Context) (AuthUser, bool) {
	id, ok := ctx.Value(ctxUserID).(uuid.UUID)
	if !ok {
		return AuthUser{}, false
	}
	isAdmin, _ := ctx.Value(ctxIsAdmin).(bool)
	return AuthUser{ID: id, IsAdmin: isAdmin}, true
}

func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, ctxRequestID, id)
}

func RequestIDFromCtx(ctx context.Context) string {
	s, _ := ctx.Value(ctxRequestID).(string)
	return s
}

func WithCSRFToken(ctx context.Context, t string) context.Context {
	return context.WithValue(ctx, ctxCSRFToken, t)
}

func CSRFTokenFromCtx(ctx context.Context) string {
	s, _ := ctx.Value(ctxCSRFToken).(string)
	return s
}
