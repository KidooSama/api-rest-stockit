package usecases

import (
	"context"
	"errors"
	"log/slog"

	"github.com/KidooSama/api-rest-stockit/internal/models"
	"github.com/KidooSama/api-rest-stockit/internal/repositories"

	"github.com/google/uuid"
)

type UseCases struct {
	repos *repositories.Repositories
}

var ErrUserAlreadyExist = errors.New("user already exists")

func New(repos *repositories.Repositories) *UseCases {
	return &UseCases{
		repos: repos,
	}
}

// obs: pode retornar error se quiser melhorar o retorno caso exista erro
func (u UseCases) GetAll(ctx context.Context) ([]models.User, error) {
	return u.repos.User.GetAll(ctx)
}

func (u UseCases) Add(ctx context.Context, newUser models.CreateUserRequest) (uuid.UUID, error) {
	exists, err := u.repos.User.EmailExists(ctx, newUser.Email)
	if err != nil {
		return uuid.Nil, err
	}
	if exists {
		slog.Error("this user already exists", "email", newUser.Email)
		return uuid.Nil, ErrUserAlreadyExist
	}

	repoRequest := models.User{
		ID:    uuid.New(),
		Name:  newUser.Name,
		Email: newUser.Email,
	}

	if err := u.repos.User.Add(ctx, repoRequest); err != nil {
		return uuid.Nil, err
	}
	return repoRequest.ID, nil
}
