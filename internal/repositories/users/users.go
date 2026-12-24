package users

import (
	"context"

	"github.com/KidooSama/api-rest-stockit/internal/models"
	"gorm.io/gorm"
)

type Users struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Users {
	return &Users{db: db}
}

func (u *Users) GetAll(ctx context.Context) ([]models.User, error) {
	return gorm.G[models.User](u.db).Find(ctx)
}

func (u *Users) EmailExists(ctx context.Context, email string) (bool, error) {
	count, err := gorm.G[models.User](u.db).Where("email = ?", email).Count(ctx, "id")
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (u *Users) Add(ctx context.Context, newUser models.User) error {
	return gorm.G[models.User](u.db).Create(ctx, &newUser)
}

// func (u *Users) Delete(ctx context.Context, id uuid.UUID) (int, error) {
// 	return gorm.G[models.User](u.db).Delete(ctx)
// }
