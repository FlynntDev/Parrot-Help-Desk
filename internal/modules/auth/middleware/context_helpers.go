package middleware

import (
	"context"

	authdomain "github.com/FlynntDev/Parrot-Help-Desk/internal/modules/auth/domain"
)

func WithUser(ctx context.Context, user *authdomain.UserContext) context.Context {
	return context.WithValue(ctx, userContextKey, user)
}

func FromContext(ctx context.Context) (*authdomain.UserContext, bool) {
	user, ok := ctx.Value(userContextKey).(*authdomain.UserContext)
	return user, ok
}
