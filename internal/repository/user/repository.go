package user

import (
	"context"

	"github.com/razedwell/go-base/internal/domain/user"
)

type Repository interface {
	FindByEmail(ctx context.Context, email string) (*user.User, error)
}
