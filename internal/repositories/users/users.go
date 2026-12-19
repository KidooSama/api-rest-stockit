package users

import "github.com/KidooSama/api-rest-stockit/internal/models"

// porque nao importar o models user//porque assim nao conseguiria usar metodos(??)
type Users struct {
	users []models.User
}

func New() *Users {
	return &Users{users: make([]models.User, 0)}
}

func (u *Users) GetAll() []models.User {
	return u.users
}

func (u *Users) EmailExists(email string) bool {
	for _, v := range u.users {
		if v.Email == email {
			return true
		}
	}
	return false
}

func (u *Users) Add(newUser models.User) {
	u.users = append(u.users, newUser)
}
