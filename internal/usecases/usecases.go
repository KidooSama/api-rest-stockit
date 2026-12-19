package usecases

import (
	"errors"
	"log/slog"

	"github.com/KidooSama/api-rest-stockit/internal/models"
	"github.com/KidooSama/api-rest-stockit/internal/repositories"

	"github.com/google/uuid"
)

type UseCases struct {
	repos *repositories.Repositories
}

func New(repos *repositories.Repositories) *UseCases {
	return &UseCases{
		repos: repos,
	}
}

// obs: pode retornar error se quiser melhorar o retorno caso exista erro
func (u UseCases) GetAll() []models.User {
	users := u.repos.User.GetAll()
	return users
}

func (u UseCases) Add(newUser models.CreateUserRequest) (uuid.UUID, error) {
	exists := u.repos.User.EmailExists(newUser.Email)
	if exists {
		slog.Error("this user already exists", "email", newUser)

		return uuid.Nil, errors.New("user already exists")
	}
	repoRequest := models.User{
		ID:    uuid.New(),
		Name:  newUser.Name,
		Email: newUser.Email,
	}

	u.repos.User.Add(repoRequest)
	return repoRequest.ID, nil
}
