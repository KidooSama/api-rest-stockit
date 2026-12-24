package repositories

import (
	"context"

	"github.com/KidooSama/api-rest-stockit/internal/models"
	"github.com/KidooSama/api-rest-stockit/internal/repositories/users"
	"gorm.io/gorm"
)

type Repositories struct {
	User interface {
		GetAll(ctx context.Context) ([]models.User, error)
		Add(ctx context.Context, newUser models.User) error
		EmailExists(ctx context.Context, email string) (bool, error)
	}
}

func New(db *gorm.DB) *Repositories {
	return &Repositories{
		User: users.New(db),
	}
}
