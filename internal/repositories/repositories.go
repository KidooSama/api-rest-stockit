package repositories

import (
	"github.com/KidooSama/api-rest-stockit/internal/models"
	"github.com/KidooSama/api-rest-stockit/internal/repositories/users"
)

type Repositories struct {
	User interface {
		GetAll() []models.User
		Add(newUser models.User)
		EmailExists(email string) bool
	}
}

func New() *Repositories {
	return &Repositories{
		User: users.New(),
	}
}
