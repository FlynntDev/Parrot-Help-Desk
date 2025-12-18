package middleware

import (
	"context"

	authDomain "github.com/FlynntDev/Parrot-Help-Desk/internal/modules/auth/domain"
)

func WithUser(ctx context.Context, user *authDomain.UserContext) context.Context {
	return context.WithValue(ctx, userContextKey, user)
}

func FromContext(ctx context.Context) (*authDomain.UserContext, bool) {
	user, ok := ctx.Value(userContextKey).(*authDomain.UserContext)
	return user, ok
}
