package user

import (
	"apartner/app/api/internal/types"
	"apartner/internal/db/models"
)

func WrapUser(user *models.ApUser) *types.User {
	return &types.User{
		Id:     user.ID,
		Email:  user.Email,
		Name:   user.Name,
		Gender: user.Gender,
		Avatar: user.Avatar,
		Bio:    user.Bio,
		Region: user.Region,
		Labels: user.GetLabels(),
	}
}
