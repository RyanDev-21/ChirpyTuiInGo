package user

import (
	"time"

	"github.com/google/uuid"
)

type UserItf interface {
	GetUserDetails()
	SaveUserDetails(user *User)
}

type userData struct {
	id        uuid.UUID
	name      string
	email     string
	createdAt time.Time
	updatedAt time.Time
	isRed     bool
}

func (u userData) GetUserDetails() *User {
	return &User{
		ID:        u.id,
		Name:      u.name,
		Email:     u.email,
		CreatedAt: u.createdAt,
		UpdatedAt: u.updatedAt,
		IsRED:     u.isRed,
	}
}

func (u *userData) SaveUserDetails(user *User) {
	u.id = user.ID
	u.name = user.Name
	u.email = user.Email
	u.createdAt = user.CreatedAt
	u.updatedAt = user.UpdatedAt
	u.isRed = user.IsRED
}
