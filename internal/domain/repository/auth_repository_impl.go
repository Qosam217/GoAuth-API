package repository

import (
	"goAuth/internal/domain/model"
	"goAuth/internal/infrastructure/database"
)

type authRepositoryImpl struct{}

func NewAuthRepository() *authRepositoryImpl {
	return &authRepositoryImpl{}
}

func (r *authRepositoryImpl) GetUserPermissions(userID uint) ([]model.Permission, error) {
	var user model.User

	err := database.DB.
		Preload("Roles.Permissions").
		Preload("Permissions").
		First(&user.ID).Error

	if err != nil {
		return nil, err
	}

	permMap := make(map[string]model.Permission)

	// dari role
	for _, role := range user.Roles {
		for _, p := range role.Permissions {
			key := p.Resource + ":" + p.Action
			permMap[key] = p
		}
	}

	// dari user override
	for _, p := range user.Permissions {
		key := p.Resource + ":" + p.Action
		permMap[key] = p
	}

	// convert ke slice
	var permissions []model.Permission
	for _, v := range permMap {
		permissions = append(permissions, v)
	}

	return permissions, nil

}
