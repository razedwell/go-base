package auth

import (
	"context"
	"errors"

	userrepo "github.com/razedwell/go-base/internal/repository/user"
	"github.com/razedwell/go-base/internal/security"
)

var ErrUnauthorized = errors.New("unauthorized")

type Service struct {
	users userrepo.Repository
	jwt   *security.JWTManager
}

func NewService(users userrepo.Repository, jwt *security.JWTManager) *Service {
	return &Service{users, jwt}
}

func (s *Service) Login(ctx context.Context, email, password string) (string, error) {
	user, err := s.users.FindByEmail(ctx, email)
	if err != nil || !security.VerifyPassword(user.HashedPassword, password) {
		return "", ErrUnauthorized
	}
	return s.jwt.Generate(user.ID)
}
